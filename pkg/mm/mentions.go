package mm

import (
	"regexp"

	"github.com/mattermost/mattermost/server/public/model"
)

// mentionRegex matches @ followed by alphanumeric characters, dots, dashes, or underscores,
// ensuring it's not part of an email address.
var mentionRegex = regexp.MustCompile(`(^|[^a-zA-Z0-9])@([a-zA-Z0-9\._-]+)`)

type CleanupPattern struct {
	Pattern     string `yaml:"pattern"`
	Replacement string `yaml:"replacement"`
}

type MessageCleaner struct {
	patterns []CleanupPattern
}

func NewMessageCleaner(patterns []CleanupPattern) *MessageCleaner {
	return &MessageCleaner{
		patterns: patterns,
	}
}

// CleanMessage removes all user mentions and applies custom cleanup patterns.
func (mc *MessageCleaner) CleanMessage(message string) string {
	// 1. Remove mentions (Logins)
	message = mentionRegex.ReplaceAllString(message, "$1")

	// 2. Apply custom patterns
	for _, p := range mc.patterns {
		re, err := regexp.Compile(p.Pattern)
		if err != nil {
			// Skip invalid patterns for now
			continue
		}
		message = re.ReplaceAllString(message, p.Replacement)
	}

	return message
}

// CleanPost removes all user mentions and applies custom cleanup patterns to the Post's message.
func (mc *MessageCleaner) CleanPost(post *model.Post) {
	if post == nil {
		return
	}
	post.Message = mc.CleanMessage(post.Message)
}
