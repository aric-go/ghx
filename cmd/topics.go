package cmd

import (
	"fmt"
	"sort"
	"strings"

	"ghx/internal/ui"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const maxTopics = 20

func newTopicsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "topics [list|add|rm]",
		Aliases: []string{"tp"},
		Short:   viper.GetString("cmd.topics.short"),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			ref, err := targetRef(cmd)
			if err != nil {
				return err
			}
			c := client(cmd)

			action := "list"
			if len(args) > 0 {
				action = args[0]
			}
			names, _ := cmd.Flags().GetStringSlice("names")
			if len(args) > 1 {
				names = append(names, strings.Split(strings.Join(args[1:], ","), ",")...)
			}

			var cur struct {
				Names []string `json:"names"`
			}
			if err := c.JSON(ctx, ref.Path("/topics"), &cur); err != nil {
				return err
			}

			switch action {
			case "list":
				if asJSON(cmd) {
					return ui.JSON(cmd.OutOrStdout(), cur.Names)
				}
				fmt.Fprintln(cmd.OutOrStdout(), strings.Join(cur.Names, ","))
				return nil

			case "add", "rm":
				if len(names) == 0 {
					return fmt.Errorf("%s needs topic names, e.g. -n cli,golang", action)
				}
				next, changed := applyTopicDelta(cur.Names, names, action == "add")
				if !changed {
					if action == "add" {
						fmt.Fprintln(cmd.OutOrStdout(), "already present")
					} else {
						fmt.Fprintln(cmd.OutOrStdout(), "already absent")
					}
					return nil
				}
				if len(next) > maxTopics {
					return fmt.Errorf("would exceed %d topics (%d)", maxTopics, len(next))
				}
				if err := c.Mutate(ctx, "PUT", ref.Path("/topics"), map[string]any{"names": next}); err != nil {
					return err
				}
				if !c.DryRun {
					fmt.Fprintf(cmd.OutOrStdout(), "%s: %s\n", action, strings.Join(next, ","))
				}
				return nil
			}
			return fmt.Errorf("unknown topics action %q (want list|add|rm)", action)
		},
	}
	cmd.Flags().StringSliceP("names", "n", nil, "topic names, repeatable or comma-separated")
	return cmd
}

func applyTopicDelta(cur, in []string, add bool) ([]string, bool) {
	set := map[string]bool{}
	for _, n := range cur {
		set[strings.ToLower(strings.TrimSpace(n))] = true
	}
	changed := false
	for _, n := range in {
		n = strings.ToLower(strings.TrimSpace(n))
		if n == "" {
			continue
		}
		if add && !set[n] {
			set[n] = true
			changed = true
		}
		if !add && set[n] {
			delete(set, n)
			changed = true
		}
	}
	out := make([]string, 0, len(set))
	for n := range set {
		out = append(out, n)
	}
	sort.Strings(out)
	return out, changed
}
