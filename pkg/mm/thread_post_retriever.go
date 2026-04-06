package mm

import "context"

type ThreadPostRetriever struct {
	Mm             Client
	S              Storage
	MessageCleaner *MessageCleaner
}

func (tpr ThreadPostRetriever) RetrieveThread(parentPost string) error {
	data, err := tpr.Mm.FetchThread(context.Background(), parentPost, 100)
	if err != nil {
		return err
	}

	var res []StoredMMPost
	for _, vi := range data.Order {
		v := data.Posts[vi]

		if tpr.MessageCleaner != nil {
			tpr.MessageCleaner.CleanPost(v)
		}

		resv := StoredMMPost{
			MMPost:       v,
			Channel:      v.ChannelId,
			ParentThread: parentPost,
		}

		res = append(res, resv)
	}

	return tpr.S.Write(res)
}
