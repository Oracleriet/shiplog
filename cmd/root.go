package cmd

import (
	"github.com/spf13/cobra"
)

var (
	flagRepo   string
	flagOutput string
	flagToken  string
)

var rootCmd = &cobra.Command{
	Use:   "shiplog <prev-tag> <new-tag>",
	Short: "Generate Markdown release notes from merged GitHub pull requests",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		return nil
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.Flags().StringVarP(&flagRepo, "repo", "r", "", "GitHub repo in owner/repo format (default: auto-detect from git remote)")
	rootCmd.Flags().StringVarP(&flagOutput, "output", "o", "", "Write output to file (default: stdout)")
	rootCmd.Flags().StringVar(&flagToken, "token", "", "GitHub API token (default: GITHUB_TOKEN env var or gh CLI auth)")
}
