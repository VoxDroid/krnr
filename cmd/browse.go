package cmd

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/VoxDroid/krnr/internal/registry"
)

func fuzzyContains(haystack, needle string) bool {
	h := []rune(strings.ToLower(haystack))
	n := []rune(strings.ToLower(needle))
	if len(n) == 0 {
		return true
	}
	ni := 0
	for _, r := range h {
		if r == n[ni] {
			ni++
			if ni == len(n) {
				return true
			}
		}
	}
	return false
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List saved command sets with optional tag or fuzzy filtering",
	RunE: func(cmd *cobra.Command, _ []string) error {
		tagFilter, _ := cmd.Flags().GetString("tag")
		textFilter, _ := cmd.Flags().GetString("filter")
		fuzzyFlag, _ := cmd.Flags().GetBool("fuzzy")

		return withRepo(func(_ *sql.DB, repo *registry.Repository) error {
			var sets []registry.CommandSet
			var err error
			if tagFilter != "" {
				sets, err = repo.ListCommandSetsByTag(tagFilter)
			} else {
				sets, err = repo.ListCommandSets()
			}
			if err != nil {
				return err
			}
			count := 0
			for _, s := range sets {
				hay := s.Name + " " + s.Description.String + " " + strings.Join(s.Tags, " ")
				if textFilter != "" {
					if fuzzyFlag {
						if !fuzzyContains(hay, textFilter) {
							continue
						}
					} else if !strings.Contains(strings.ToLower(hay), strings.ToLower(textFilter)) {
						continue
					}
				}
				tagSuffix := ""
				if len(s.Tags) > 0 {
					tagSuffix = " [#" + strings.Join(s.Tags, " #") + "]"
				}
				if s.Description.Valid && strings.TrimSpace(s.Description.String) != "" {
					_, _ = fmt.Fprintf(stdoutDst, "%s%s — %s\n", s.Name, tagSuffix, s.Description.String)
				} else {
					_, _ = fmt.Fprintf(stdoutDst, "%s%s\n", s.Name, tagSuffix)
				}
				count++
			}
			if count == 0 {
				_, _ = fmt.Fprintln(stdoutDst, "No command sets found.")
			}
			return nil
		})
	},
}

var describeCmd = &cobra.Command{
	Use:   "describe <name>",
	Short: "Show full metadata and commands for a saved command set",
	Args:  cobra.ExactArgs(1),
	RunE: func(_ *cobra.Command, args []string) error {
		return withRepo(func(_ *sql.DB, repo *registry.Repository) error {
			cs, err := repo.GetCommandSetByName(args[0])
			if err != nil {
				return err
			}
			if cs == nil {
				return fmt.Errorf("command set '%s' not found", args[0])
			}
			_, _ = fmt.Fprintf(stdoutDst, "Name: %s\n", cs.Name)
			if cs.Description.Valid && strings.TrimSpace(cs.Description.String) != "" {
				_, _ = fmt.Fprintf(stdoutDst, "Description: %s\n", cs.Description.String)
			}
			if cs.AuthorName.Valid && strings.TrimSpace(cs.AuthorName.String) != "" {
				if cs.AuthorEmail.Valid && strings.TrimSpace(cs.AuthorEmail.String) != "" {
					_, _ = fmt.Fprintf(stdoutDst, "Author: %s <%s>\n", cs.AuthorName.String, cs.AuthorEmail.String)
				} else {
					_, _ = fmt.Fprintf(stdoutDst, "Author: %s\n", cs.AuthorName.String)
				}
			}
			if len(cs.Tags) > 0 {
				_, _ = fmt.Fprintf(stdoutDst, "Tags: %s\n", strings.Join(cs.Tags, ", "))
			}
			_, _ = fmt.Fprintln(stdoutDst, "Commands:")
			for i, c := range cs.Commands {
				_, _ = fmt.Fprintf(stdoutDst, "  %d. %s\n", i+1, c.Command)
			}
			return nil
		})
	},
}

func init() {
	listCmd.Flags().String("tag", "", "Filter by tag name")
	listCmd.Flags().String("filter", "", "Filter by text search")
	listCmd.Flags().Bool("fuzzy", false, "Enable fuzzy matching for text filter")
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(describeCmd)
}
