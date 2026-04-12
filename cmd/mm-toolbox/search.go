package main

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	pkg "github.com/kepkin/mattermost-chat-research/pkg/mm"
)

var searchCmd = &cobra.Command{
	Use:     "search [query]",
	Short:   "Search for posts using mattermost query",
	Args:    cobra.ExactArgs(1),
	Example: "mm-toolbox --curl-file curl.txt search 'in: support-chat from: user123'",
	RunE: func(cmd *cobra.Command, args []string) error {
		cl, err := NewMMClientFromCurlFile(curlFile)
		if err != nil {
			return err
		}

		if teamID == "" {
			teamID, err = DeduceTeamID(context.Background(), cl)
			if err != nil {
				return err
			}
		}

		dataPosts, err := cl.DoPostSearch(context.Background(), teamID, pkg.PostSearchRequest{
			Terms: args[0],
		})
		if err != nil {
			return err
		}

		for _, k := range dataPosts.Order {
			v := dataPosts.Posts[k]
			tt := pkg.NewHumanTimeFromMs(v.CreateAt)
			fmt.Println(v.RootId, " - ", tt.Format(time.RFC3339), " - ", v.Message)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
