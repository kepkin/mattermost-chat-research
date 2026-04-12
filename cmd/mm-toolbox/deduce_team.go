package main

import (
	"context"
	"fmt"

	"github.com/kepkin/mattermost-chat-research/pkg/mm"
)

func DeduceTeamID(ctx context.Context, cl mm.Client) (string, error) {
	teams, err := cl.GetTeams(ctx)
	if err != nil {
		return "", err
	}

	if len(teams) == 0 {
		return "", fmt.Errorf("no teams found")
	}

	if len(teams) == 1 {
		return teams[0].Id, nil
	}

	fmt.Println("Found teams:")
	for _, t := range teams {
		fmt.Printf("  %s: %s\n", t.Id, t.DisplayName)
	}
	return "", fmt.Errorf("multiple teams found, please specify team id")
}
