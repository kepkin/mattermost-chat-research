package mm

import (
	"context"
	"fmt"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
)

type FetchPost struct {
	Order      []string
	Posts      map[string]MMPost
	NextPostId string `json:"next_post_id"`
	PrevPostId string `json:"prev_post_id"`
	HasNext    bool   `json:"has_next"`
}

type MMPost = *model.Post

type TimeMilli struct {
	time.Time
}

func (t TimeMilli) MarshalText() ([]byte, error) {
	return []byte(fmt.Sprint(t.Unix())), nil
}

func (t TimeMilli) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprint(t.Unix())), nil
}

type HumanTime struct {
	time.Time
}

func NewHumanTimeFromMs(millis int64) HumanTime {
	return HumanTime{time.Unix(int64(millis/1000), millis%1000*1000)}
}

func (t HumanTime) String() string {
	return t.Format(time.RFC3339)
}

func (t HumanTime) MarshalText() ([]byte, error) {
	return []byte(t.Format(time.RFC3339)), nil
}

func (t HumanTime) MarshalJSON() ([]byte, error) {
	return []byte(t.Format(time.RFC3339)), nil
}

type PostSearchRequest struct {
	Page                   int    `json:"page"`
	PerPage                int    `json:"per_page"`
	Terms                  string `json:"terms"`
	TimeZoneOffset         int    `json:"time_zone_offset"`
	IncludeDeletedChannels bool   `json:"include_deleted_channels"`
	IsOrSearch             bool   `json:"is_or_search"`
}

type Team struct {
	Id                 string `json:"id"`
	CreateAt           int64  `json:"create_at"`
	UpdateAt           int64  `json:"update_at"`
	DeleteAt           int64  `json:"delete_at"`
	DisplayName        string `json:"display_name"`
	Name               string `json:"name"`
	Description        string `json:"description"`
	Email              string `json:"email"`
	Type               string `json:"type"`
	CompanyName        string `json:"company_name"`
	AllowedDomains     string `json:"allowed_domains"`
	InviteId           string `json:"invite_id"`
	AllowOpenInvite    bool   `json:"allow_open_invite"`
	LastTeamIconUpdate int64  `json:"last_team_icon_update"`
}

type Channel struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type FetchChannelPostsRequest struct {
	ChannelID string
	BeforeID  string
	AfterID   string
}

type Client interface {
	DoPostSearch(ctx context.Context, teamID string, req PostSearchRequest) (FetchPost, error)
	FetchChannelPosts(ctx context.Context, req FetchChannelPostsRequest) (FetchPost, error)
	FetchThread(ctx context.Context, postID string, perPage int) (FetchPost, error)
	GetTeams(ctx context.Context) ([]Team, error)
	SearchChannel(ctx context.Context, teamID string, prefix string) ([]Channel, error)
	GetUsersByUsernames(ctx context.Context, usernames []string) ([]*model.User, error)
	GetUserByID(ctx context.Context, userID string) (*model.User, error)
}

type UserIDToLogin interface {
	GetLogin(ctx context.Context, userID string) (string, error)
}
