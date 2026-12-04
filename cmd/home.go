package cmd

import (
	"errors"
	"fmt"
	"strings"

	"ghx/internal/ghapi"
	"ghx/internal/repo"
	"ghx/internal/ui"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type homeState struct {
	Homepage string `json:"homepage"`
}

func newHomeCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "home [show|<url>|pages|clear]",
		Aliases: []string{"hp"},
		Short:   viper.GetString("cmd.home.short"),
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			ref, err := targetRef(cmd)
			if err != nil {
				return err
			}
			c := client(cmd)

			var state homeState
			if err := c.JSON(ctx, ref.Path(""), &state); err != nil {
				return err
			}

			action := "show"
			if len(args) == 1 {
				action = args[0]
			}

			switch action {
			case "show":
				url := state.Homepage
				if url == "" {
					url = "(unset)"
				}
				if asJSON(cmd) {
					return ui.JSON(cmd.OutOrStdout(), map[string]string{
						"repo":     ref.String(),
						"homepage": state.Homepage,
					})
				}
				ui.Table(cmd.OutOrStdout(), [][2]string{
					{"repo", ref.String()},
					{"homepage", url},
				})
				return nil

			case "clear":
				return setHomepage(cmd, c, ref, state.Homepage, "")

			case "pages":
				var pages pagesState
				switch err := c.JSON(ctx, ref.Path("/pages"), &pages); {
				case errors.Is(err, ghapi.ErrNotFound):
					return fmt.Errorf("pages is disabled, run: ghx pages enable")
				case err != nil:
					return err
				case pages.HTMLURL == "":
					return fmt.Errorf("pages has no url yet (first build pending?), run: ghx pages status")
				}
				return setHomepage(cmd, c, ref, state.Homepage, pages.HTMLURL)

			default:
				if !strings.HasPrefix(action, "http://") && !strings.HasPrefix(action, "https://") {
					return fmt.Errorf("unknown target %q (want show|pages|clear or an http(s) URL)", action)
				}
				return setHomepage(cmd, c, ref, state.Homepage, action)
			}
		},
	}
}

// setHomepage writes the Website field via gh repo edit; equal values are a noop.
func setHomepage(cmd *cobra.Command, c ghapi.Client, ref repo.Ref, current, target string) error {
	out := cmd.OutOrStdout()
	if sameHomepage(current, target) {
		if target == "" {
			fmt.Fprintln(out, "already unset")
		} else {
			fmt.Fprintf(out, "already %s\n", target)
		}
		return nil
	}
	if err := c.Exec(cmd.Context(), "repo", "edit", ref.String(), "--homepage", target); err != nil {
		return err
	}
	if c.DryRun {
		return nil
	}
	if target == "" {
		fmt.Fprintln(out, "homepage cleared")
		return nil
	}
	fmt.Fprintf(out, "homepage: %s\n", target)
	return nil
}

// sameHomepage compares with the trailing slash ignored: GitHub stores what you send,
// so "https://x.io/repo/" and "https://x.io/repo" should not ping-pong.
func sameHomepage(a, b string) bool {
	return strings.TrimRight(a, "/") == strings.TrimRight(b, "/")
}
