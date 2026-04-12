package main

import (
	"context"
	"os"

	"github.com/spf13/cobra"
	"github.com/kepkin/mattermost-chat-research/pkg/mm"
	pkg "github.com/kepkin/mattermost-chat-research/pkg/mm"
)

var getThreadOutFormat string

var getThreadCmd = &cobra.Command{
	Use:   "get-thread <thread-id/url>",
	Short: "Get a specific thread",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, endpoint, err := parseCurlFile(curlFile)
		if err != nil {
			return err
		}
		cl := mm.NewClient(client, endpoint)

		rootID := deduceBeforeIDFormLink(args[0], endpoint)

		config, err := LoadConfig(substituteConfigPath)
		if err != nil {
			return err
		}

		var roles mm.UserIDToRole
		if !noSubstitute {
			roles, err = NewUserIDToRole(context.Background(), cl, config.Assistant)
			if err != nil {
				return err
			}
		}

		formatter, err := SelectFormatter(getThreadOutFormat)
		if err != nil {
			return err
		}

		logins := mm.NewCachedUserIDToLogin(mm.NewMMUserIDToLogin(cl), 100)

		store := pkg.Storage{
			Formatter: formatter,
			Roles:     roles,
			Writer:    os.Stdout,
			Logins:    logins,
		}
		tpr := pkg.ThreadPostRetriever{
			Mm:             cl,
			S:              store,
			MessageCleaner: mm.NewMessageCleaner(config.DataCleanupPatterns),
		}

		return tpr.RetrieveThread(rootID)
	},
}

func init() {
	getThreadCmd.Flags().StringVarP(&getThreadOutFormat, "out", "o", "table", "Output format (table, ndjson, or <plugin-path>)")

	rootCmd.AddCommand(getThreadCmd)
}
