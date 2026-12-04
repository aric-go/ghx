package cmd

import (
	"errors"

	"ghx/internal/ghapi"
	"ghx/internal/ui"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type statusView struct {
	Repo          string   `json:"repo"`
	Visibility    string   `json:"visibility"`
	DefaultBranch string   `json:"default_branch"`
	Homepage      string   `json:"homepage,omitempty"`
	Pages         string   `json:"pages"`
	PagesURL      string   `json:"pages_url,omitempty"`
	Actions       string   `json:"actions"`
	Topics        []string `json:"topics"`
}

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "status",
		Aliases: []string{"st"},
		Short:   viper.GetString("cmd.status.short"),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			ref, err := targetRef(cmd)
			if err != nil {
				return err
			}
			c := client(cmd)
			view := statusView{Repo: ref.String()}

			var settings struct {
				Visibility    string `json:"visibility"`
				DefaultBranch string `json:"default_branch"`
				Homepage      string `json:"homepage"`
			}
			if err := c.JSON(ctx, ref.Path(""), &settings); err != nil {
				return err
			}
			view.Visibility = settings.Visibility
			view.DefaultBranch = settings.DefaultBranch
			view.Homepage = settings.Homepage

			var pages struct {
				HTMLURL string `json:"html_url"`
				Status  string `json:"status"`
			}
			switch err := c.JSON(ctx, ref.Path("/pages"), &pages); {
			case errors.Is(err, ghapi.ErrNotFound):
				view.Pages = "disabled"
			case err != nil:
				return err
			default:
				view.Pages = "enabled"
				view.PagesURL = pages.HTMLURL
			}

			var actions struct {
				Enabled bool `json:"enabled"`
			}
			switch err := c.JSON(ctx, ref.Path("/actions/permissions"), &actions); {
			case errors.Is(err, ghapi.ErrNotFound):
				view.Actions = "disabled"
			case err != nil:
				return err
			default:
				view.Actions = map[bool]string{true: "enabled", false: "disabled"}[actions.Enabled]
			}

			var topics struct {
				Names []string `json:"names"`
			}
			if err := c.JSON(ctx, ref.Path("/topics"), &topics); err == nil {
				view.Topics = topics.Names
			}

			if asJSON(cmd) {
				return ui.JSON(cmd.OutOrStdout(), view)
			}
			ui.Table(cmd.OutOrStdout(), statusRows(view))
			return nil
		},
	}
}

func statusRows(v statusView) [][2]string {
	topics := "-"
	if len(v.Topics) > 0 {
		topics = joinComma(v.Topics)
	}
	pages := v.Pages
	if v.PagesURL != "" {
		pages += " (" + v.PagesURL + ")"
	}
	homepage := v.Homepage
	if homepage == "" {
		homepage = "(unset)"
	}
	return [][2]string{
		{"repo", v.Repo},
		{"visibility", v.Visibility},
		{"default branch", v.DefaultBranch},
		{"pages", pages},
		{"homepage", homepage},
		{"actions", v.Actions},
		{"topics", topics},
	}
}
