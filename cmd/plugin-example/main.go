package main

import (
	"io"
	"strings"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/kepkin/mattermost-chat-research/pkg/mm"
)

var Formatter mm.Formatter

func init() {
	Formatter = &MyFormatter{}
}

type Object struct {
	Id         string
	Message    string
	CategoryL0 string
	CategoryL1 string
	level      int
	Parts      []Parts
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
		Id: data[0].Id,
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
	}

	var conversation strings.Builder
	for _, p := range obj.Parts {
		conversation.WriteString(p.Role)
		conversation.WriteString(":\n")
		conversation.WriteString(p.Message)
		conversation.WriteString("\n")
	}

	yamlData := NewDataFromPost(data[0].MMPost, conversation.String())
	yamlData.Metadata.SubtenoCategory["l0"] = obj.CategoryL0
	yamlData.Metadata.SubtenoCategory["l1"] = obj.CategoryL1

	return saveYaml(obj.Id, yamlData, "./data")
}
