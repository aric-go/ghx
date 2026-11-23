package cmd

import (
	"errors"
	"fmt"

	"ghx/internal/ghapi"
	"ghx/internal/ui"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type pagesState struct {
	Status    string `json:"status"`
	HTMLURL   string `json:"html_url"`
	BuildType string `json:"build_type"`
}

func newPagesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "pages [enable|disable|status]",
		Aliases: []string{"pg"},
		Short:   viper.GetString("cmd.pages.short"),
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			action := "status"
			if len(args) == 1 {
				action = args[0]
			}
			ctx := cmd.Context()
			ref, err := targetRef(cmd)
			if err != nil {
				return err
			}
			c := client(cmd)
			branch, _ := cmd.Flags().GetString("branch")
			path, _ := cmd.Flags().GetString("path")
			buildType, _ := cmd.Flags().GetString("build-type")

			var cur pagesState
			err = c.JSON(ctx, ref.Path("/pages"), &cur)
			enabled := err == nil
			if err != nil && !errors.Is(err, ghapi.ErrNotFound) {
				return err
			}

			switch action {
			case "status":
				if !enabled {
					fmt.Fprintln(cmd.OutOrStdout(), "disabled")
					return nil
				}
				if asJSON(cmd) {
					return ui.JSON(cmd.OutOrStdout(), cur)
				}
				ui.Table(cmd.OutOrStdout(), [][2]string{
					{"repo", ref.String()},
					{"pages", "enabled"},
					{"url", cur.HTMLURL},
					{"build type", cur.BuildType},
				})
				return nil

			case "disable":
				if !enabled {
					fmt.Fprintln(cmd.OutOrStdout(), "already disabled")
					return nil
				}
				if err := c.Mutate(ctx, "DELETE", ref.Path("/pages"), nil); err != nil {
					return err
				}
				if !c.DryRun {
					fmt.Fprintln(cmd.OutOrStdout(), "disabled")
				}
				return nil

			case "enable":
				if enabled {
					fmt.Fprintf(cmd.OutOrStdout(), "already enabled: %s\n", cur.HTMLURL)
					return nil
				}
				var body map[string]any
				switch buildType {
				case "workflow":
					body = map[string]any{"build_type": "workflow"}
				case "legacy":
					body = map[string]any{"source": map[string]string{"branch": branch, "path": path}}
				default:
					return fmt.Errorf("unknown build type %q (want legacy|workflow)", buildType)
				}
				if err := c.Mutate(ctx, "POST", ref.Path("/pages"), body); err != nil {
					return err
				}
				if c.DryRun {
					return nil
				}
				var created pagesState
				if err := c.JSON(ctx, ref.Path("/pages"), &created); err != nil {
					return err
				}
				fmt.Fprintf(cmd.OutOrStdout(), "enabled: %s\n", created.HTMLURL)
				return nil
			}
			return fmt.Errorf("unknown pages action %q (want enable|disable|status)", action)
		},
	}
	cmd.Flags().StringP("branch", "b", "main", "source branch for legacy build")
	cmd.Flags().StringP("path", "p", "/", "source path for legacy build")
	cmd.Flags().StringP("build-type", "t", "legacy", "build type: legacy|workflow")
	return cmd
}
