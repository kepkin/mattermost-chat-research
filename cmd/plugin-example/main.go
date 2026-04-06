package main

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/mattermost/mattermost/server/public/model"
	"mattermost-chat-research.kepkin.github.com/pkg/mm"
)

var Formatter mm.Formatter

func init() {
	Formatter = &MyFormatter{}
}

type Object struct {
	Id         string `json:"id"`
	CreateAt   int64  `json:"create_at"`
	Message    string `json:"message"`
	FullText   string `json:"full_text"`
	ReplyCount int64  `json:"reply_count"`
	CategoryL0 string `json:"category_l0,omitempty"`
	CategoryL1 string `json:"category_l1,omitempty"`

	level int

	Parts []Parts `json:"parts"`
}

type Parts struct {
	Message string `json:"message"`
	Role    string `json:"role"`
}

func (o *Object) AddCategory(val string) {
	switch o.level {
	case 0:
		o.CategoryL0 = val
	case 1:
		o.CategoryL1 = val
	}

	o.level++
}

type MyFormatter struct{}

func (f *MyFormatter) Write(data []mm.StoredMMPost, w io.Writer) error {
	obj := Object{
		Id:         data[0].Id,
		CreateAt:   data[0].CreateAt,
		ReplyCount: int64(len(data) - 1),
	}

	for _, d := range data {
		parts := Parts{
			Message: d.Message,
			Role:    d.UserLogin,
		}

		if obj.Message == "" {
			obj.Message = d.Message
		}

		if d.Message == "" && d.Props != nil {
			attachments := d.MMPost.Attachments()
			for _, v := range attachments {
				if v.Actions != nil {
					for _, action := range v.Actions {
						if action.Type == "select" {
							obj.AddCategory(action.DefaultOption)
						}
					}
				}
			}
		}

		if fromBot, ok := d.GetProp(model.PostPropsFromBot).(string); ok {
			if fromBot == "true" {
				continue
			}
		}
		obj.Parts = append(obj.Parts, parts)
		obj.FullText += strings.ToUpper(parts.Role) + ":\n" + parts.Message + "\n\n"
	}

	resvJson, err := json.Marshal(obj)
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
	return nil
}
