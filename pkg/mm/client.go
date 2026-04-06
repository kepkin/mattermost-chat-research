package mm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"

	"github.com/mattermost/mattermost/server/public/model"
)

type mmClient struct {
	cl       *http.Client
	endpoint string
}

func NewMMClient(cookieHeaderValue string, endpoint string) (*mmClient, error) {
	cookies, err := http.ParseCookie(cookieHeaderValue)
	if err != nil {
		return nil, err
	}

	urlV, err := url.Parse(endpoint)
	if err != nil {
		return nil, err
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	jar.SetCookies(urlV, cookies)
	client := &http.Client{
		Jar: jar,
	}

	return &mmClient{
		cl:       client,
		endpoint: endpoint,
	}, nil
}

func NewClient(cl *http.Client, endpoint string) Client {
	return &mmClient{
		cl:       cl,
		endpoint: endpoint,
	}
}

func (m *mmClient) FetchChannelPosts(ctx context.Context, in FetchChannelPostsRequest) (FetchPost, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%v/api/v4/channels/%v/posts", m.endpoint, in.ChannelID), nil)
	if err != nil {
		return FetchPost{}, err
	}

	q := req.URL.Query()
	q.Set("before", in.BeforeID)
	q.Set("skipFetchThreads", "false")
	q.Set("collapsedThreads", "true")
	q.Set("collapsedThreadsExtended", "false")
	req.URL.RawQuery = q.Encode()

	return m.doReqFetchPost(req)
}

func (m *mmClient) FetchThread(ctx context.Context, postID string, perPage int) (FetchPost, error) {
	if perPage == 0 {
		perPage = 100
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%v/api/v4/posts/%v/thread", m.endpoint, postID), nil)
	if err != nil {
		return FetchPost{}, err
	}

	q := req.URL.Query()
	q.Set("perPage", fmt.Sprint(perPage))
	q.Set("skipFetchThreads", "false")
	q.Set("collapsedThreads", "true")
	q.Set("collapsedThreadsExtended", "false")
	q.Set("direction", "down")
	req.URL.RawQuery = q.Encode()

	return m.doReqFetchPost(req)
}

// relevant documention for API
// https://developers.mattermost.com/api-documentation/#/operations/SearchPosts
func (m *mmClient) DoPostSearch(ctx context.Context, teamID string, req PostSearchRequest) (FetchPost, error) {
	if req.PerPage == 0 {
		req.PerPage = 100
	}

	reqBody, err := json.Marshal(req)
	if err != nil {
		return FetchPost{}, err
	}

	rreq, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%v/api/v4/teams/%v/posts/search", m.endpoint, teamID), bytes.NewBuffer(reqBody))
	if err != nil {
		return FetchPost{}, err
	}

	return m.doReqFetchPost(rreq)
}

func (m *mmClient) GetTeams(ctx context.Context) ([]Team, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%v/api/v4/users/me/teams", m.endpoint), nil)
	if err != nil {
		return nil, err
	}

	resp, err := m.cl.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("status code %v", resp.Status)
	}

	if !strings.Contains(resp.Header.Get("content-type"), "application/json") {
		return nil, fmt.Errorf("content-type is not application/json: %v", resp.Header.Get("content-type"))
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var result []Team
	err = json.Unmarshal(data, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (m *mmClient) SearchChannel(ctx context.Context, teamID string, prefix string) ([]Channel, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%v/api/v4/teams/%v/channels/search_autocomplete", m.endpoint, teamID), nil)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Set("name", prefix)
	req.URL.RawQuery = q.Encode()

	resp, err := m.cl.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("status code %v", resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var result []Channel
	err = json.Unmarshal(data, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (m *mmClient) GetUsersByUsernames(ctx context.Context, usernames []string) ([]*model.User, error) {
	reqBody, err := json.Marshal(usernames)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%v/api/v4/users/usernames", m.endpoint), bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}

	resp, err := m.cl.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("status code %v", resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result []*model.User
	err = json.Unmarshal(data, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (m *mmClient) GetUserByID(ctx context.Context, userID string) (*model.User, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%v/api/v4/users/%v", m.endpoint, userID), nil)
	if err != nil {
		return nil, err
	}

	resp, err := m.cl.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("status code %v", resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result *model.User
	err = json.Unmarshal(data, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (m *mmClient) doReqFetchPost(req *http.Request) (FetchPost, error) {
	resp, err := m.cl.Do(req)
	if err != nil {
		return FetchPost{}, err
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return FetchPost{}, fmt.Errorf("status code %v", resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return FetchPost{}, err
	}
	result := FetchPost{}

	err = json.Unmarshal(data, &result)
	if err != nil {
		return FetchPost{}, err
	}

	return result, nil
}
