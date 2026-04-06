package mm

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/assert"
)

func TestMessageCleaner_CleanMessage(t *testing.T) {
	mr := NewMessageCleaner(nil)

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Single mention in the middle",
			input:    "Hello @aln how are you",
			expected: "Hello  how are you",
		},
		{
			name:     "Mention at the start",
			input:    "@aln please check this",
			expected: " please check this",
		},
		{
			name:     "Mention at the end",
			input:    "Check this, @aln",
			expected: "Check this, ",
		},
		{
			name:     "Multiple mentions",
			input:    "Cc: @user1 @user.2 @user-3 @user_4",
			expected: "Cc:    ",
		},
		{
			name:     "No mentions",
			input:    "Hello World",
			expected: "Hello World",
		},
		{
			name:     "Email should not be affected",
			input:    "Contact aln@gmail.com for help",
			expected: "Contact aln@gmail.com for help",
		},
		{
			name:     "Mention with special characters in message",
			input:    "Hi @user! How's it going?",
			expected: "Hi ! How's it going?",
		},
		{
			name:     "Mention in brackets",
			input:    "(@aln) check this",
			expected: "() check this",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, mr.CleanMessage(tt.input))
		})
	}
}

func TestMessageCleaner_CleanPost(t *testing.T) {
	mr := NewMessageCleaner(nil)
	post := &model.Post{
		Message: "Hello @aln",
	}

	mr.CleanPost(post)
	assert.Equal(t, "Hello ", post.Message)

	mr.CleanPost(nil) // Should not panic
}
