package dateutil

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestParseMonth(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		want      time.Time
		expectErr bool
	}{
		{
			name:      "valid month",
			input:     "07-2025",
			want:      time.Date(2025, time.July, 1, 0, 0, 0, 0, time.UTC),
			expectErr: false,
		},
		{
			name:      "invalid format",
			input:     "2025-07",
			expectErr: true,
		},
		{
			name:      "invalid month",
			input:     "13-2025",
			expectErr: true,
		},
		{
			name:      "empty string",
			input:     "",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseMonth(tt.input)
			if tt.expectErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.True(t, got.Equal(tt.want))
		})
	}
}

func TestFormatMonth(t *testing.T) {
	tests := []struct {
		name  string
		input time.Time
		want  string
	}{
		{
			name:  "utc time",
			input: time.Date(2025, time.July, 1, 0, 0, 0, 0, time.UTC),
			want:  "07-2025",
		},
		{
			name:  "non-utc timezone",
			input: time.Date(2025, time.July, 1, 3, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
			want:  "07-2025",
		},
		{
			name:  "first day of month",
			input: time.Date(2025, time.July, 1, 10, 30, 0, 0, time.UTC),
			want:  "07-2025",
		},
		{
			name:  "middle of month",
			input: time.Date(2025, time.July, 15, 10, 30, 0, 0, time.UTC),
			want:  "07-2025",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatMonth(tt.input)
			require.Equal(t, tt.want, got)
		})
	}
}
