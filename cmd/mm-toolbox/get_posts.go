package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/kepkin/mattermost-chat-research/pkg/mm"
)

var (
	getPostsBeforeID string

	getPostsFromDate string
	getPostsTillDate string

	getPostsRecursive bool
	getPostsOutFormat string
)

var getPostsCmd = &cobra.Command{
	Use:   "get-posts [channel]",
	Short: "Get posts from a channel",
	Args: func(cmd *cobra.Command, args []string) error {
		if err := cobra.ExactArgs(1)(cmd, args); err != nil {
			return err
		}

		if getPostsBeforeID != "" && getPostsTillDate != "" {
			return fmt.Errorf("cannot use both --before-id and --till-date")
		}

		if getPostsFromDate != "" {
			if err := validateDateFormat(getPostsFromDate); err != nil {
				return fmt.Errorf("invalid from-date %q: %w", getPostsFromDate, err)
			}
		}

		if getPostsTillDate != "" {
			if err := validateDateFormat(getPostsTillDate); err != nil {
				return fmt.Errorf("invalid till-date %q: %w", getPostsTillDate, err)
			}
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		channelName := args[0]
		client, endpoint, err := parseCurlFile(curlFile)
		if err != nil {
			return err
		}
		cl := mm.NewClient(client, endpoint)

		getPostsBeforeID = deduceBeforeIDFormLink(getPostsBeforeID, endpoint)

		if teamID == "" {
			teamID, err = DeduceTeamID(context.Background(), cl)
			if err != nil {
				return err
			}
		}

		channelID, err := deduceChannelID(context.Background(), cl, teamID, channelName)
		if err != nil {
			return err
		}

		if getPostsBeforeID == "" && getPostsTillDate != "" {
			rootPostRetriever := mm.NearestRootPostRetriever{
				Mm: cl,
			}

			getPostsBeforeID, err = rootPostRetriever.FindNearestRootPost(context.Background(), teamID, channelName, getPostsTillDate)
			if err != nil {
				return err
			}
		}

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
		formatter, err := SelectFormatter(getPostsOutFormat)
		if err != nil {
			return err
		}

		logins := mm.NewCachedUserIDToLogin(mm.NewMMUserIDToLogin(cl), 100)

		store := mm.Storage{
			Formatter: formatter,
			Roles:     roles,
			Writer:    os.Stdout,
			Logins:    logins,
		}

		mr := mm.NewMessageCleaner(config.DataCleanupPatterns)
		tpr := mm.ThreadPostRetriever{
			Mm:             cl,
			S:              store,
			MessageCleaner: mr,
		}
		cpr := mm.ChannelPostsRetriever{
			Mm:             cl,
			Tpr:            tpr,
			S:              store,
			Recursive:      getPostsRecursive,
			MessageCleaner: mr,
		}

		return cpr.RetrievePosts(channelID, getPostsBeforeID, getPostsFromDate)
	},
}

func init() {
	getPostsCmd.Flags().StringVarP(&getPostsBeforeID, "before-id", "b", "", "Will get all posts before this post-id (excluding this one). Conflicts with --till-date")
	getPostsCmd.Flags().StringVarP(&getPostsFromDate, "from", "f", "", "Fetch from this date (YYYY-MM-DD)")
	getPostsCmd.Flags().StringVarP(&getPostsTillDate, "to", "t", "", "Fetch till this date (YYYY-MM-DD). Conflicts with --before-id")
	getPostsCmd.Flags().BoolVarP(&getPostsRecursive, "recursive", "r", false, "Will include all answers in posts")
	getPostsCmd.Flags().StringVarP(&getPostsOutFormat, "out", "o", "table", "Output format (table, ndjson, or <plugin-path>)")

	getPostsCmd.MarkFlagRequired("from")

	rootCmd.AddCommand(getPostsCmd)
}

func deduceChannelID(ctx context.Context, cl mm.Client, teamID string, channel string) (string, error) {
	query := channel
	if !strings.HasPrefix(channel, "~") {
		query = "~" + channel
	}
	channels, err := cl.SearchChannel(ctx, teamID, query)
	if err != nil {
		return "", err
	}
	var channelID string
	for _, c := range channels {
		if c.Name == channel {
			channelID = c.Id
			break
		}
	}

	if channelID == "" {
		if len(channels) > 1 {
			fmt.Println("Found channels:")
			for _, c := range channels {
				fmt.Printf("  %s: %s\n", c.Id, c.Name)
			}
			return "", fmt.Errorf("multiple channels found, please specify channel id")
		}
		return "", fmt.Errorf("channel %v not found", channel)
	}

	return channelID, nil
}

func validateDateFormat(date string) error {
	if date == "" {
		return nil
	}
	_, err := time.Parse(time.DateOnly, date)
	return err
}

// Tries to get post id from URL, or just returns original value of beforeID
// Example: https://community.mattermost.com/team/channel/post/123456789 -> 123456789
func deduceBeforeIDFormLink(beforeID string, endpoint string) string {
	if endpoint == "" || beforeID == "" {
		return beforeID
	}

	if strings.HasPrefix(beforeID, endpoint) {
		parts := strings.Split(beforeID, "/")
		return parts[len(parts)-1]
	}

	return beforeID
}
