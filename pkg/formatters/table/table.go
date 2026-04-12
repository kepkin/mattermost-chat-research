package table

import (
	"fmt"
	"io"
	"strings"

	"github.com/kepkin/mattermost-chat-research/pkg/mm"
)

type PostMapper func(mm.StoredMMPost) []string

type TableStorage struct {
	mapper PostMapper
}

func NewTableStorage(mapper PostMapper) *TableStorage {
	return &TableStorage{
		mapper: mapper,
	}
}

func (nd *TableStorage) Write(data []mm.StoredMMPost, w io.Writer) error {
	for i := range data {

		d := data[i]
		if d.RootId == "" {
			fmt.Fprint(w, "\n---\n")
		}

		fields := nd.mapper(d)
		line := strings.Join(fields, "\t") + "\n"

		_, err := fmt.Fprint(w, line)
		if err != nil {
			return err
		}
	}
	return nil
}
