package main

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

var getTeamsCmd = &cobra.Command{
	Use:   "get-teams",
	Short: "Get teams for the current user",
	RunE: func(cmd *cobra.Command, args []string) error {
		cl, err := NewMMClientFromCurlFile(curlFile)
		if err != nil {
			return err
		}

		teams, err := cl.GetTeams(context.TODO())
		if err != nil {
			return err
		}

		for _, team := range teams {
			fmt.Printf("ID: %s, Name: %s, DisplayName: %s\n", team.Id, team.Name, team.DisplayName)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(getTeamsCmd)
}
