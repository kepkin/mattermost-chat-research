package mm

import (
	"context"
	"time"
)

type ChannelPostsRetriever struct {
	Mm Client
	S  Storage

	Tpr            ThreadPostRetriever
	Recursive      bool
	MessageCleaner *MessageCleaner
}

func (cpr ChannelPostsRetriever) RetrievePosts(channelID string, getPostsBeforeID string, getPostFromDate string) error {
	var finish bool
	var stopAt int64

	t, err := time.Parse(time.DateOnly, getPostFromDate)
	if err != nil {
		return err
	}
	stopAt = t.UnixMilli()

	beforeID := getPostsBeforeID

	for !finish {

		req := FetchChannelPostsRequest{
			ChannelID: channelID,
			BeforeID:  beforeID,
		}

		data, err := cpr.Mm.FetchChannelPosts(context.Background(), req)
		if err != nil {
			return err
		}

		if len(data.Order) == 0 {
			break
		}

		for _, vi := range data.Order {
			v := data.Posts[vi]

			if v.CreateAt < stopAt {
				finish = true
				break
			}

			if cpr.MessageCleaner != nil {
				cpr.MessageCleaner.CleanPost(v)
			}

			if cpr.Recursive {
				cpr.Tpr.RetrieveThread(v.Id)
			} else {
				resv := StoredMMPost{
					MMPost:  v,
					Channel: channelID,
				}
				cpr.S.Write([]StoredMMPost{resv})
			}
		}

		beforeID = data.PrevPostId
		if beforeID == "" {
			break
		}
	}

	return nil
}
