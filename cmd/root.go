package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"ghx/internal/config"
	"ghx/internal/ghapi"
	"ghx/internal/repo"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// version is injected at build time via -ldflags "-X cmd.version=<ver>".
var version = "1.0.0"

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:     "ghx",
		Short:   viper.GetString("app.description"),
		Version: version,
		Run: func(cmd *cobra.Command, args []string) {
			if banner := viper.GetString("app.banner"); banner != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\n", banner)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "🌈 %s!\n\n", viper.GetString("app.welcome"))
			_ = cmd.Help()
		},
	}
	root.SetVersionTemplate("{{with .Name}}{{printf \"%s \" .}}{{end}}{{printf \"version %s\" .Version}}\n")
	root.SilenceUsage = true
	root.SilenceErrors = true
	root.PersistentFlags().BoolP("dry-run", "D", false, "print the request without sending it")
	root.PersistentFlags().StringP("output", "o", "text", "output format: text|json")
	root.PersistentFlags().StringP("repo", "R", "", "target repo as owner/repo (default: origin)")
	registerCommands(root)
	return root
}

func registerCommands(root *cobra.Command) {
	root.AddCommand(newStatusCmd())
	root.AddCommand(newVisibilityCmd())
	root.AddCommand(newPagesCmd())
	root.AddCommand(newHomeCmd())
	root.AddCommand(newTopicsCmd())
	root.AddCommand(newDoctorCmd())
}

var rootCmd = newRootCmd()

// Execute runs the root command. It is called by main.main().
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(exitCode(err))
	}
}

// exitCode keeps the documented contract: 1 usage, 2 gh or API failure.
func exitCode(err error) int {
	var ghErr *ghapi.Error
	switch {
	case errors.As(err, &ghErr),
		errors.Is(err, ghapi.ErrNotFound),
		errors.Is(err, ghapi.ErrScope),
		errors.Is(err, ghapi.ErrRateLimit):
		return 2
	}
	return 1
}

func init() {
	if err := config.InitConfig(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading config:", err)
		os.Exit(1)
	}
	// Rebuild now that strings.yml is loaded, so subcommand Short texts resolve.
	rootCmd = newRootCmd()
}

func client(cmd *cobra.Command) ghapi.Client {
	dry, _ := cmd.Root().PersistentFlags().GetBool("dry-run")
	return ghapi.Client{Bin: "gh", DryRun: dry, Out: cmd.OutOrStdout()}
}

func targetRef(cmd *cobra.Command) (repo.Ref, error) {
	override, _ := cmd.Root().PersistentFlags().GetString("repo")
	return repo.Resolve(override, ".")
}

func asJSON(cmd *cobra.Command) bool {
	f, _ := cmd.Root().PersistentFlags().GetString("output")
	return f == "json"
}

func joinComma(v []string) string { return strings.Join(v, ",") }

func joinSpace(v []string) string { return strings.Join(v, " ") }
