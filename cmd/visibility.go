package cmd

import (
	"fmt"

	"ghx/internal/ui"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var validVisibility = map[string]bool{"public": true, "private": true, "internal": true}

func newVisibilityCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "visibility [public|private|internal]",
		Aliases: []string{"vis"},
		Short:   viper.GetString("cmd.visibility.short"),
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			ref, err := targetRef(cmd)
			if err != nil {
				return err
			}
			c := client(cmd)

			var settings struct {
				Visibility string `json:"visibility"`
			}
			if err := c.JSON(ctx, ref.Path(""), &settings); err != nil {
				return err
			}

			if len(args) == 0 {
				if asJSON(cmd) {
					return ui.JSON(cmd.OutOrStdout(), map[string]string{
						"repo":       ref.String(),
						"visibility": settings.Visibility,
					})
				}
				ui.Table(cmd.OutOrStdout(), [][2]string{
					{"repo", ref.String()},
					{"visibility", settings.Visibility},
				})
				return nil
			}

			target := args[0]
			if !validVisibility[target] {
				return fmt.Errorf("unknown visibility %q (want public|private|internal)", target)
			}
			if settings.Visibility == target {
				fmt.Fprintf(cmd.OutOrStdout(), "already %s\n", target)
				return nil
			}
			argv := []string{
				"repo", "edit", ref.String(),
				"--visibility", target,
				"--accept-visibility-change-consequences",
			}
			return c.Exec(ctx, argv...)
		},
	}
}
