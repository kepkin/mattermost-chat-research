package mm

import (
	"context"
	"fmt"
)

type NearestRootPostRetriever struct {
	Mm Client
}

func (n NearestRootPostRetriever) FindNearestRootPost(ctx context.Context, teamID, channelName, date string) (string, error) {
	terms := fmt.Sprintf("in:%s before:%s", channelName, date)
	
	page := 0
	perPage := 100

	for {
		req := PostSearchRequest{
			Terms:   terms,
			Page:    page,
			PerPage: perPage,
		}

		data, err := n.Mm.DoPostSearch(ctx, teamID, req)
		if err != nil {
			return "", err
		}

		if len(data.Order) == 0 {
			// No more results
			break
		}

		for _, postID := range data.Order {
			post, ok := data.Posts[postID]
			if !ok {
				continue
			}

			if post.RootId == "" {
				return post.Id, nil
			}
		}

		// If no root post on this page, go to next page
		page++
		
		// Safety check to avoid infinite loop if there's an issue with pagination return
		// Mattermost search usually has a limit or doesn't return same results.
		// If we get fewer than perPage results and no root post was found, we are likely done.
		if len(data.Order) < perPage {
			break
		}
	}

	return "", fmt.Errorf("no root post found in channel %s before %s", channelName, date)
}
