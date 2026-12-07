package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFmtDate(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{"monthly", "201506", "2015-06", false},
		{"daily", "20150622", "2015-06-22", false},
		{"custom (empty)", "", "", false},
		{"leap", "20240229", "2024-02-29", false},
		{"bad length", "2015", "", true},
		{"too long", "201506221", "", true},
		{"invalid month", "201513", "", true},
		{"invalid day", "20150632", "", true},
		{"not a number", "abcdef", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FmtDate(tt.in)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
