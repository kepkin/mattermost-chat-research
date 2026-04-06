package mm

import (
	"encoding/json"
	"testing"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/assert"
)

const exampleThreadMessage = `
{
	"id": "4oj9b7z763yjupg5g1hsejiurw",
	"create_at": 1752594771856,
	"update_at": 1752594771856,
	"edit_at": 0,
	"delete_at": 0,
	"is_pinned": false,
	"user_id": "b6hpw79ya3gume3wct6pnumnrw",
	"channel_id": "89a74udjf3go9cqgecmym7spwh",
	"root_id": "csyuonn5yff4m87yispae5ugia",
	"original_id": "",
	"message": "It's a last time we have received hardware",
	"type": "",
	"props": {},
	"hashtags": "",
	"pending_post_id": "",
	"reply_count": 0,
	"last_reply_at": 0,
	"participants": null,
	"metadata": {}
}`

const exampleThread = `
{
    "order": [
        "i1365qe5zibc3fi4jzsjiq1ydy",
        "44g7bcy5rpg88di18a764hjaqo"
    ],
    "posts": {
        "1yis319hpirdtx76cpah8h618y": {
            "id": "1yis319hpirdtx76cpah8h618y",
            "create_at": 1752676605014,
            "update_at": 1752676605014,
            "edit_at": 0,
            "delete_at": 0,
            "is_pinned": false,
            "user_id": "3dn4r9d9afgdxmxoftsp6g55pr",
            "channel_id": "89a74udjf3go9cqgecmym7spwh",
            "root_id": "csyuonn5yff4m87yispae5ugia",
            "original_id": "",
            "message": "Okay",
            "type": "",
            "props": {},
            "hashtags": "",
            "pending_post_id": "",
            "reply_count": 0,
            "last_reply_at": 0,
            "participants": null,
            "metadata": {}
        },
        "44g7bcy5rpg88di18a764hjaqo": {
            "id": "44g7bcy5rpg88di18a764hjaqo",
            "create_at": 1752594607011,
            "update_at": 1752594607011,
            "edit_at": 0,
            "delete_at": 0,
            "is_pinned": false,
            "user_id": "3dn4r9d9afgdxmxoftsp6g55pr",
            "channel_id": "89a74udjf3go9cqgecmym7spwh",
            "root_id": "csyuonn5yff4m87yispae5ugia",
            "original_id": "",
            "message": "abra cadabra",
            "type": "",
            "props": {},
            "hashtags": "",
            "pending_post_id": "",
            "reply_count": 0,
            "last_reply_at": 0,
            "participants": null,
            "metadata": {}
        }
    },
    "next_post_id": "",
    "prev_post_id": "",
    "has_next": false,
    "first_inaccessible_post_time": 0
}`

const examplePost = `
{
	"id": "coxg7cc96jgfxjk8i3gkdd8k8o",
	"create_at": 1728627217468,
	"update_at": 1728629394494,
	"edit_at": 0,
	"delete_at": 0,
	"is_pinned": false,
	"user_id": "4wiqaz4j8irbb8tapfppc4tqra",
	"channel_id": "89a74udjf3go9cqgecmym7spwh",
	"root_id": "",
	"original_id": "",
	"message": "Merged change into code",
	"type": "",
	"props": {},
	"hashtags": "",
	"pending_post_id": "",
	"has_reactions": true,
	"reply_count": 2,
	"last_reply_at": 1728627816474,
	"participants": [
	{
		"id": "1jwc3r4jbjfmier4fnepag34pe",
		"delete_at": 0,
		"username": "",
		"auth_service": "",
		"email": "",
		"nickname": "",
		"first_name": "",
		"last_name": "",
		"position": "",
		"roles": "",
		"locale": "",
		"timezone": null,
		"disable_welcome_email": false
	},
	{
		"id": "4wiqaz4j8irbb8tapfppc4tqra",
		"delete_at": 0,
		"username": "",
		"auth_service": "",
		"email": "",
		"nickname": "",
		"first_name": "",
		"last_name": "",
		"position": "",
		"roles": "",
		"locale": "",
		"timezone": null,
		"disable_welcome_email": false
	}
	],
	"metadata": {
	"emojis": [
		{
		"id": "f576oembjibxxnxiufqdnkwkbr",
		"create_at": 1663936448064,
		"update_at": 1663936448064,
		"delete_at": 0,
		"creator_id": "7zu88o3mojrjbxrd45sytpbh1w",
		"name": "jr-approve"
		},
		{
		"id": "tahqmkowb7g9ir6r1odcd859hc",
		"create_at": 1664442559736,
		"update_at": 1664442559736,
		"delete_at": 0,
		"creator_id": "yghekqigp3gpmea4tyu91nzato",
		"name": "k8s"
		}
	],
	"reactions": [
		{
		"user_id": "1jwc3r4jbjfmier4fnepag34pe",
		"post_id": "coxg7cc96jgfxjk8i3gkdd8k8o",
		"emoji_name": "k8s",
		"create_at": 1728627217599,
		"update_at": 1728627217599,
		"delete_at": 0,
		"remote_id": "",
		"channel_id": "89a74udjf3go9cqgecmym7spwh"
		},
		{
		"user_id": "ab4u67x13p8y5qb51de8ioim4y",
		"post_id": "coxg7cc96jgfxjk8i3gkdd8k8o",
		"emoji_name": "jr-approve",
		"create_at": 1728629394491,
		"update_at": 1728629394491,
		"delete_at": 0,
		"remote_id": "",
		"channel_id": "89a74udjf3go9cqgecmym7spwh"
		}
	]
	}
}`

func skipTestMMPostStruct(t *testing.T) {
	sut := &model.Post{}
	json.Unmarshal([]byte(examplePost), &sut)

	assert.Equal(t,
		&model.Post{
			Id:         "coxg7cc96jgfxjk8i3gkdd8k8o",
			CreateAt:   1728627217468,
			UpdateAt:   1728629394494,
			UserId:     "4wiqaz4j8irbb8tapfppc4tqra",
			Message:    "Merged change into code",
			ReplyCount: 2,
		},
		sut)
}
