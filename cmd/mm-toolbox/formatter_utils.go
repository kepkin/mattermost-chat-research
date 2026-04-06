package main

import (
	"context"
	"fmt"
	"os"
	"plugin"

	"gopkg.in/yaml.v3"
	"mattermost-chat-research.kepkin.github.com/pkg/formatters/ndjson"
	"mattermost-chat-research.kepkin.github.com/pkg/formatters/table"
	"mattermost-chat-research.kepkin.github.com/pkg/mm"
)

type ToolboxConfig struct {
	Assistant           []string            `yaml:"assistant"`
	DataCleanupPatterns []mm.CleanupPattern `yaml:"data_cleanup_patterns"`
}

type ConcreteUserIDToRole struct {
	userIdMapping map[string]string
	loginSet      map[string]struct{}
}

func (c *ConcreteUserIDToRole) GetLogin(userLogin string) string {
	if _, ok := c.loginSet[userLogin]; ok {
		return "assistant"
	}
	return "client"
}

func (c *ConcreteUserIDToRole) GetRole(userID string) string {
	if role, ok := c.userIdMapping[userID]; ok {
		return role
	}
	return "client"
}

func LoadFormatterPlugin(path string) (mm.Formatter, error) {
	p, err := plugin.Open(path + ".so")
	if err != nil {
		return nil, err
	}

	// 2. Look up the exported variable "Formatter"
	symbol, err := p.Lookup("Formatter")
	if err != nil {
		return nil, err
	}

	// 3. Assert the type of the symbol
	greeterPtr, ok := symbol.(*mm.Formatter)
	if !ok {
		return nil, fmt.Errorf("Unexpected type for Formatter")
	}
	return *greeterPtr, nil
}

func LoadConfig(path string) (*ToolboxConfig, error) {
	if path == "" {
		return &ToolboxConfig{}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return &ToolboxConfig{}, fmt.Errorf("failed to read config: %w", err)
	}

	var config ToolboxConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return &ToolboxConfig{}, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}

func NewUserIDToRole(ctx context.Context, cl mm.Client, assistants []string) (mm.UserIDToRole, error) {
	if len(assistants) == 0 {
		return nil, nil
	}

	users, err := cl.GetUsersByUsernames(ctx, assistants)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch assistant users: %w", err)
	}

	mapping := make(map[string]string)
	for _, u := range users {
		mapping[u.Id] = "assistant"
	}

	loginSet := make(map[string]struct{})
	for _, u := range users {
		loginSet[u.Username] = struct{}{}
	}

	return &ConcreteUserIDToRole{userIdMapping: mapping, loginSet: loginSet}, nil
}

func SelectFormatter(format string) (mm.Formatter, error) {
	switch format {
	case "ndjson":
		return ndjson.NewNDJsonStorage(), nil
	case "table":
		return table.NewTableStorage(DefaultTableMapping), nil
	default:
		return LoadFormatterPlugin(format)
	}
}

func DefaultTableMapping(p mm.StoredMMPost) []string {
	return []string{
		p.UserLogin,
		mm.NewHumanTimeFromMs(p.CreateAt).String(),
		p.Message,
	}
}
