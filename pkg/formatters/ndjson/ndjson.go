package ndjson

import (
	"encoding/json"
	"io"

	"github.com/kepkin/mattermost-chat-research/pkg/mm"
)

type NDJsonStorage struct{}

func NewNDJsonStorage() *NDJsonStorage {
	return &NDJsonStorage{}
}

func (nd *NDJsonStorage) Write(data []mm.StoredMMPost, w io.Writer) error {
	for i := range data {

		resvJson, err := json.Marshal(data[i])
		if err != nil {
			return err
		}

		_, err = w.Write(resvJson)
		if err != nil {
			return err
		}

		_, err = w.Write([]byte("\n"))
		if err != nil {
			return err
		}
	}
	return nil
}
