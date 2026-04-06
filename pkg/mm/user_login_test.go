package mm

import (
	"context"
	"errors"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestMMUserIDToLogin_GetLogin(t *testing.T) {
	mockClient := new(MockClient)
	getter := NewMMUserIDToLogin(mockClient)

	t.Run("success", func(t *testing.T) {
		userID := "user123"
		expectedLogin := "jdoe"
		
		mockClient.On("GetUserByID", mock.Anything, userID).Return(&model.User{Username: expectedLogin}, nil).Once()

		login, err := getter.GetLogin(context.Background(), userID)

		assert.NoError(t, err)
		assert.Equal(t, expectedLogin, login)
		mockClient.AssertExpectations(t)
	})

	t.Run("error", func(t *testing.T) {
		userID := "user456"
		
		mockClient.On("GetUserByID", mock.Anything, userID).Return((*model.User)(nil), errors.New("api error")).Once()

		login, err := getter.GetLogin(context.Background(), userID)

		assert.Error(t, err)
		assert.Equal(t, "", login)
		mockClient.AssertExpectations(t)
	})
}

func TestCachedUserIDToLogin_GetLogin(t *testing.T) {
	mockGetter := new(mockUserIDToLogin)
	cached := NewCachedUserIDToLogin(mockGetter, 2)

	t.Run("caches results", func(t *testing.T) {
		userID := "user1"
		login := "login1"

		mockGetter.On("GetLogin", mock.Anything, userID).Return(login, nil).Once()

		// First call - should call getter
		res1, err := cached.GetLogin(context.Background(), userID)
		assert.NoError(t, err)
		assert.Equal(t, login, res1)

		// Second call - should use cache
		res2, err := cached.GetLogin(context.Background(), userID)
		assert.NoError(t, err)
		assert.Equal(t, login, res2)

		mockGetter.AssertExpectations(t)
	})

	t.Run("respects limit and evicts FIFO", func(t *testing.T) {
		// Reset mock
		mockGetter = new(mockUserIDToLogin)
		cached = NewCachedUserIDToLogin(mockGetter, 2)

		// Fill cache to limit (2)
		mockGetter.On("GetLogin", mock.Anything, "u1").Return("l1", nil).Once()
		mockGetter.On("GetLogin", mock.Anything, "u2").Return("l2", nil).Once()

		cached.GetLogin(context.Background(), "u1")
		cached.GetLogin(context.Background(), "u2")

		// Add third element - should evict u1
		mockGetter.On("GetLogin", mock.Anything, "u3").Return("l3", nil).Once()
		cached.GetLogin(context.Background(), "u3")

		// u1 should be gone, so calling it again should trigger getter
		mockGetter.On("GetLogin", mock.Anything, "u1").Return("l1", nil).Once()
		res, err := cached.GetLogin(context.Background(), "u1")
		assert.NoError(t, err)
		assert.Equal(t, "l1", res)

		mockGetter.AssertExpectations(t)
	})
}

type mockUserIDToLogin struct {
	mock.Mock
}

func (m *mockUserIDToLogin) GetLogin(ctx context.Context, userID string) (string, error) {
	args := m.Called(ctx, userID)
	return args.String(0), args.Error(1)
}
