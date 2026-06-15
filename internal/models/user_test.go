package models

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name     string
		dob      time.Time
		now      time.Time
		expected int
	}{
		{
			name:     "Birthday has already occurred this year",
			dob:      time.Date(1990, time.May, 10, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2026, time.June, 15, 0, 0, 0, 0, time.UTC),
			expected: 36, // 2026 - 1990 = 36. June is after May.
		},
		{
			name:     "Birthday has not occurred yet this year",
			dob:      time.Date(1990, time.October, 10, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2026, time.June, 15, 0, 0, 0, 0, time.UTC),
			expected: 35, // 2026 - 1990 - 1 = 35. June is before October.
		},
		{
			name:     "Birthday is today",
			dob:      time.Date(1990, time.June, 15, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2026, time.June, 15, 0, 0, 0, 0, time.UTC),
			expected: 36, // Birthday is exactly today.
		},
		{
			name:     "Birthday is tomorrow (same month)",
			dob:      time.Date(1990, time.June, 16, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2026, time.June, 15, 0, 0, 0, 0, time.UTC),
			expected: 35,
		},
		{
			name:     "Born on Leap Day - birthday not occurred yet in non-leap year",
			dob:      time.Date(2020, time.February, 29, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2023, time.February, 28, 0, 0, 0, 0, time.UTC),
			expected: 2, // 2023 - 2020 - 1 = 2
		},
		{
			name:     "Born on Leap Day - birthday occurred on March 1 in non-leap year",
			dob:      time.Date(2020, time.February, 29, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2023, time.March, 1, 0, 0, 0, 0, time.UTC),
			expected: 3, // 2023 - 2020 = 3
		},
		{
			name:     "DOB in the future",
			dob:      time.Date(2028, time.January, 1, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2026, time.June, 15, 0, 0, 0, 0, time.UTC),
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := CalculateAge(tt.dob, tt.now)
			if actual != tt.expected {
				t.Errorf("CalculateAge() = %d, expected %d", actual, tt.expected)
			}
		})
	}
}
