package cmd

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"

	"ghx/internal/ghapi"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newDoctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "doctor",
		Aliases: []string{"doc"},
		Short:   viper.GetString("cmd.doctor.short"),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			blocking := false
			report := func(level, check, detail string) {
				fmt.Fprintf(out, "%-4s %-12s %s\n", level, check, detail)
			}

			versionLine, err := capture("gh", "--version")
			if err != nil {
				report("fail", "gh", "not found in PATH")
				blocking = true
			} else {
				report("ok", "gh", firstLine(versionLine))
			}

			authOut, err := capture("gh", "auth", "status")
			if err != nil {
				report("warn", "auth", "not logged in, run: gh auth login")
			} else {
				report("ok", "auth", authDetail(authOut))
			}

			ref, err := targetRef(cmd)
			if err != nil {
				report("fail", "origin", err.Error())
				blocking = true
			} else {
				report("ok", "origin", ref.String())
			}

			var rl struct {
				Resources struct {
					Core struct {
						Limit     int `json:"limit"`
						Remaining int `json:"remaining"`
					} `json:"core"`
				} `json:"resources"`
			}
			if err := client(cmd).JSON(cmd.Context(), "rate_limit", &rl); err != nil {
				report("warn", "rate limit", err.Error())
			} else {
				detail := fmt.Sprintf("%d/%d remaining", rl.Resources.Core.Remaining, rl.Resources.Core.Limit)
				if rl.Resources.Core.Remaining < 100 {
					report("warn", "rate limit", detail)
				} else {
					report("ok", "rate limit", detail)
				}
			}

			if blocking {
				return &ghapi.Error{Msg: "doctor found blocking issues"}
			}
			return nil
		},
	}
}

// capture runs gh and returns combined stdout+stderr.
func capture(args ...string) (string, error) {
	cmd := exec.Command(args[0], args[1:]...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	return strings.TrimSpace(buf.String()), err
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}

// authDetail prefers the "Logged in to" line, which names the active account.
func authDetail(s string) string {
	for _, line := range strings.Split(s, "\n") {
		if strings.Contains(line, "Logged in to") {
			return strings.TrimLeft(strings.TrimSpace(line), "✓-* ")
		}
	}
	return firstLine(s)
}
