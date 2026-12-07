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

type pagesSource struct {
	Branch string `json:"branch"`
	Path   string `json:"path"`
}

type pagesState struct {
	Status    string      `json:"status"`
	HTMLURL   string      `json:"html_url"`
	BuildType string      `json:"build_type"`
	Source    pagesSource `json:"source"`
	Homepage  string      `json:"homepage"`
}

func newPagesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "pages [enable|disable|status|home|<url>|clear]",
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

			switch action {
			case "home":
				var cur pagesState
				switch err := c.JSON(ctx, ref.Path("/pages"), &cur); {
				case errors.Is(err, ghapi.ErrNotFound):
					return fmt.Errorf("pages is disabled, run: ghx pages enable")
				case err != nil:
					return err
				case cur.HTMLURL == "":
					return fmt.Errorf("pages has no url yet (first build pending?), run: ghx pages status")
				}
				return setHomepage(cmd, c, ref, cur.HTMLURL)

			case "clear":
				return setHomepage(cmd, c, ref, "")

			case "status", "enable", "disable":
				return runPagesAction(cmd, c, ref, action)

			default:
				if !strings.HasPrefix(action, "http://") && !strings.HasPrefix(action, "https://") {
					return fmt.Errorf("unknown pages action %q (want enable|disable|status|home|clear or an http(s) URL)", action)
				}
				return setHomepage(cmd, c, ref, action)
			}
		},
	}
	cmd.Flags().StringP("branch", "b", "main", "source branch for legacy build")
	cmd.Flags().StringP("path", "p", "/", "source path for legacy build")
	cmd.Flags().StringP("build-type", "t", "legacy", "build type: legacy|workflow")
	return cmd
}

// runPagesAction handles the Pages on/off/status actions only.
func runPagesAction(cmd *cobra.Command, c ghapi.Client, ref repo.Ref, action string) error {
	ctx := cmd.Context()
	out := cmd.OutOrStdout()
	branch, _ := cmd.Flags().GetString("branch")
	path, _ := cmd.Flags().GetString("path")
	buildType, _ := cmd.Flags().GetString("build-type")

	var cur pagesState
	err := c.JSON(ctx, ref.Path("/pages"), &cur)
	enabled := err == nil
	if err != nil && !errors.Is(err, ghapi.ErrNotFound) {
		return err
	}

	switch action {
	case "status":
		if !enabled {
			fmt.Fprintln(out, "disabled")
			return nil
		}
		var site struct {
			Homepage string `json:"homepage"`
		}
		if err := c.JSON(ctx, ref.Path(""), &site); err != nil {
			return err
		}
		cur.Homepage = site.Homepage
		if asJSON(cmd) {
			return ui.JSON(out, cur)
		}
		homepage := cur.Homepage
		if homepage == "" {
			homepage = "(unset)"
		}
		rows := [][2]string{
			{"repo", ref.String()},
			{"pages", "enabled"},
			{"url", cur.HTMLURL},
			{"build type", cur.BuildType},
			{"homepage", homepage},
		}
		if cur.BuildType != "workflow" {
			rows = append(rows, [2]string{"source", cur.Source.Branch + ":" + normalizePagesPath(cur.Source.Path)})
		}
		ui.Table(out, rows)
		return nil

	case "disable":
		if !enabled {
			fmt.Fprintln(out, "already disabled")
			return nil
		}
		if err := c.Mutate(ctx, "DELETE", ref.Path("/pages"), nil); err != nil {
			return err
		}
		if !c.DryRun {
			fmt.Fprintln(out, "disabled")
		}
		return nil

	case "enable":
		body, err := pagesBody(buildType, branch, path)
		if err != nil {
			return err
		}
		if enabled {
			explicit := cmd.Flags().Changed("branch") ||
				cmd.Flags().Changed("path") ||
				cmd.Flags().Changed("build-type")
			if !explicit || pagesSourceMatches(cur, buildType, branch, path) {
				fmt.Fprintf(out, "already enabled: %s\n", cur.HTMLURL)
				return nil
			}
			// Pages already on: switch source/build type in place.
			if err := c.Mutate(ctx, "PATCH", ref.Path("/pages"), body); err != nil {
				return err
			}
			if c.DryRun {
				return nil
			}
			var updated pagesState
			if err := c.JSON(ctx, ref.Path("/pages"), &updated); err != nil {
				return err
			}
			fmt.Fprintf(out, "updated: %s\n", updated.HTMLURL)
			return nil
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
		fmt.Fprintf(out, "enabled: %s\n", created.HTMLURL)
		return nil
	}
	return fmt.Errorf("unknown pages action %q (want enable|disable|status)", action)
}

// pagesBody builds the POST/PATCH payload for the requested Pages build source.
func pagesBody(buildType, branch, path string) (map[string]any, error) {
	switch buildType {
	case "workflow":
		return map[string]any{"build_type": "workflow"}, nil
	case "legacy":
		return map[string]any{
			"source": map[string]string{"branch": branch, "path": normalizePagesPath(path)},
		}, nil
	default:
		return nil, fmt.Errorf("unknown build type %q (want legacy|workflow)", buildType)
	}
}

// pagesSourceMatches reports whether an enabled Pages site already uses the source.
func pagesSourceMatches(cur pagesState, buildType, branch, path string) bool {
	currentType := cur.BuildType
	if currentType == "" {
		currentType = "legacy"
	}
	if currentType != buildType {
		return false
	}
	if buildType == "workflow" {
		return true
	}
	return cur.Source.Branch == branch && normalizePagesPath(cur.Source.Path) == normalizePagesPath(path)
}

// normalizePagesPath accepts "docs", "/docs" and "/docs/" as the same source path.
func normalizePagesPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" || p == "/" {
		return "/"
	}
	return "/" + strings.Trim(p, "/")
}

// setHomepage writes the Website field via gh repo edit; equal values are a noop.
func setHomepage(cmd *cobra.Command, c ghapi.Client, ref repo.Ref, target string) error {
	out := cmd.OutOrStdout()
	if !c.DryRun {
		var state struct {
			Homepage string `json:"homepage"`
		}
		if err := c.JSON(cmd.Context(), ref.Path(""), &state); err != nil {
			return err
		}
		if sameHomepage(state.Homepage, target) {
			if target == "" {
				fmt.Fprintln(out, "already unset")
			} else {
				fmt.Fprintf(out, "already %s\n", target)
			}
			return nil
		}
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
