package table

import (
	"bytes"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"mattermost-chat-research.kepkin.github.com/pkg/mm"
)

func TestTableStorage_Write(t *testing.T) {
	buf := &bytes.Buffer{}

	mapper := func(p mm.StoredMMPost) []string {
		return []string{p.Id, p.Message}
	}

	ts := NewTableStorage(mapper)

	post := mm.StoredMMPost{
		MMPost: &model.Post{
			Id:      "post-123",
			Message: "Hello, World!",
		},
	}

	err := ts.Write([]mm.StoredMMPost{post}, buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "\n---\npost-123\tHello, World!\n"
	if buf.String() != expected {
		t.Errorf("expected %q, got %q", expected, buf.String())
	}
}

func TestTableStorage_Write_MultipleFields(t *testing.T) {
	buf := &bytes.Buffer{}

	mapper := func(p mm.StoredMMPost) []string {
		return []string{p.Channel, p.UserId, p.Message}
	}

	ts := NewTableStorage(mapper)

	post := mm.StoredMMPost{
		MMPost: &model.Post{
			UserId:  "user-456",
			Message: "Test message",
		},
		Channel: "town-square",
	}

	err := ts.Write([]mm.StoredMMPost{post}, buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "\n---\ntown-square\tuser-456\tTest message\n"
	if buf.String() != expected {
		t.Errorf("expected %q, got %q", expected, buf.String())
	}
}
