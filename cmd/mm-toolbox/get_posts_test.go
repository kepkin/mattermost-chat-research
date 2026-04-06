package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateDateFormat(t *testing.T) {
	tests := []struct {
		name    string
		date    string
		wantErr bool
	}{
		{
			name:    "valid date",
			date:    "2026-01-01",
			wantErr: false,
		},
		{
			name:    "invalid format with time",
			date:    "2026-01-01T11:12",
			wantErr: true,
		},
		{
			name:    "empty date",
			date:    "",
			wantErr: false,
		},
		{
			name:    "invalid date string",
			date:    "not-a-date",
			wantErr: true,
		},
		{
			name:    "invalid date parts",
			date:    "2026-13-01",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDateFormat(tt.date)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
