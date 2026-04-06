package mm

import (
	"context"
	"fmt"
	"testing"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockClient struct {
	mock.Mock
}

func (m *MockClient) DoPostSearch(ctx context.Context, teamID string, req PostSearchRequest) (FetchPost, error) {
	args := m.Called(ctx, teamID, req)
	return args.Get(0).(FetchPost), args.Error(1)
}

func (m *MockClient) FetchChannelPosts(ctx context.Context, req FetchChannelPostsRequest) (FetchPost, error) {
	return FetchPost{}, nil
}

func (m *MockClient) FetchThread(ctx context.Context, postID string, perPage int) (FetchPost, error) {
	return FetchPost{}, nil
}

func (m *MockClient) GetTeams(ctx context.Context) ([]Team, error) {
	return nil, nil
}

func (m *MockClient) SearchChannel(ctx context.Context, teamID string, prefix string) ([]Channel, error) {
	return nil, nil
}

func (m *MockClient) GetUsersByUsernames(ctx context.Context, usernames []string) ([]*model.User, error) {
	return nil, nil
}

func (m *MockClient) GetUserByID(ctx context.Context, userID string) (*model.User, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(*model.User), args.Error(1)
}

func TestNearestRootPostRetriever_FindNearestRootPost(t *testing.T) {
	t.Run("found root post on first page", func(t *testing.T) {
		mockClient := new(MockClient)
		retriever := NearestRootPostRetriever{Mm: mockClient}

		req := PostSearchRequest{
			Terms:   "in:channel before:2026-03-29",
			Page:    0,
			PerPage: 100,
		}

		resp := FetchPost{
			Order: []string{"post1", "post2"},
			Posts: map[string]MMPost{
				"post1": &model.Post{Id: "post1", RootId: "parent1"}, // Reply
				"post2": &model.Post{Id: "post2", RootId: ""},        // Root
			},
		}

		mockClient.On("DoPostSearch", mock.Anything, "team1", req).Return(resp, nil)

		postID, err := retriever.FindNearestRootPost(context.Background(), "team1", "channel", "2026-03-29")

		assert.NoError(t, err)
		assert.Equal(t, "post2", postID)
		mockClient.AssertExpectations(t)
	})

	t.Run("found root post on second page", func(t *testing.T) {
		mockClient := new(MockClient)
		retriever := NearestRootPostRetriever{Mm: mockClient}

		req1 := PostSearchRequest{
			Terms:   "in:channel before:2026-03-29",
			Page:    0,
			PerPage: 100,
		}
		resp1 := FetchPost{
			Order: make([]string, 100), // Full page of replies
			Posts: make(map[string]MMPost),
		}
		for i := 0; i < 100; i++ {
			id := fmt.Sprintf("p%d", i)
			resp1.Order[i] = id
			resp1.Posts[id] = &model.Post{Id: id, RootId: "some_root"}
		}

		req2 := PostSearchRequest{
			Terms:   "in:channel before:2026-03-29",
			Page:    1,
			PerPage: 100,
		}
		resp2 := FetchPost{
			Order: []string{"root_post"},
			Posts: map[string]MMPost{
				"root_post": &model.Post{Id: "root_post", RootId: ""},
			},
		}

		mockClient.On("DoPostSearch", mock.Anything, "team1", req1).Return(resp1, nil)
		mockClient.On("DoPostSearch", mock.Anything, "team1", req2).Return(resp2, nil)

		postID, err := retriever.FindNearestRootPost(context.Background(), "team1", "channel", "2026-03-29")

		assert.NoError(t, err)
		assert.Equal(t, "root_post", postID)
		mockClient.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		mockClient := new(MockClient)
		retriever := NearestRootPostRetriever{Mm: mockClient}

		req := PostSearchRequest{
			Terms:   "in:channel before:2026-03-29",
			Page:    0,
			PerPage: 100,
		}
		resp := FetchPost{
			Order: []string{"reply1"},
			Posts: map[string]MMPost{
				"reply1": &model.Post{Id: "reply1", RootId: "root1"},
			},
		}

		mockClient.On("DoPostSearch", mock.Anything, "team1", req).Return(resp, nil)

		postID, err := retriever.FindNearestRootPost(context.Background(), "team1", "channel", "2026-03-29")

		assert.Error(t, err)
		assert.Equal(t, "", postID)
		assert.Contains(t, err.Error(), "no root post found")
		mockClient.AssertExpectations(t)
	})
}
