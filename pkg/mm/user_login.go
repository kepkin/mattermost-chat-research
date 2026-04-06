package mm

import (
	"context"
	"fmt"
	"sync"
)

type mmUserIDToLogin struct {
	client Client
}

func NewMMUserIDToLogin(client Client) UserIDToLogin {
	return &mmUserIDToLogin{
		client: client,
	}
}

func (m *mmUserIDToLogin) GetLogin(ctx context.Context, userID string) (string, error) {
	user, err := m.client.GetUserByID(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("failed to get user %v: %w", userID, err)
	}
	return user.Username, nil
}

type cachedUserIDToLogin struct {
	mu     sync.RWMutex
	cache  map[string]string
	keys   []string
	limit  int
	getter UserIDToLogin
}

func NewCachedUserIDToLogin(getter UserIDToLogin, limit int) UserIDToLogin {
	if limit <= 0 {
		limit = 100
	}
	return &cachedUserIDToLogin{
		cache:  make(map[string]string),
		keys:   make([]string, 0, limit),
		limit:  limit,
		getter: getter,
	}
}

func (c *cachedUserIDToLogin) GetLogin(ctx context.Context, userID string) (string, error) {
	c.mu.RLock()
	login, ok := c.cache[userID]
	c.mu.RUnlock()
	if ok {
		return login, nil
	}

	login, err := c.getter.GetLogin(ctx, userID)
	if err != nil {
		return "", err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// Double check if already added by another goroutine
	if _, ok := c.cache[userID]; ok {
		return login, nil
	}

	// Simple FIFO eviction
	if len(c.keys) >= c.limit {
		evict := c.keys[0]
		c.keys = c.keys[1:]
		delete(c.cache, evict)
	}

	c.cache[userID] = login
	c.keys = append(c.keys, userID)

	return login, nil
}
