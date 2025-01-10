package cmd

import (
	"testing"
	"time"
)

func TestParseZoneConfig(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    ZoneConfig
		wantErr bool
	}{
		{
			name:  "valid config with work hours",
			input: "US Team|America/New_York|09:00|17:00",
			want: ZoneConfig{
				Name:      "US Team",
				Timezone:  "America/New_York",
				WorkStart: "09:00",
				WorkEnd:   "17:00",
			},
			wantErr: false,
		},
		{
			name:  "valid config without work hours",
			input: "US Team|America/New_York",
			want: ZoneConfig{
				Name:     "US Team",
				Timezone: "America/New_York",
			},
			wantErr: false,
		},
		{
			name:    "invalid config - missing timezone",
			input:   "US Team",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseZoneConfig(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseZoneConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("parseZoneConfig() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseTimeOfDay(t *testing.T) {
	tests := []struct {
		name    string
		timeStr string
		want    time.Duration
		wantErr bool
	}{
		{
			name:    "valid time - morning",
			timeStr: "09:00",
			want:    9 * time.Hour,
			wantErr: false,
		},
		{
			name:    "valid time - afternoon with minutes",
			timeStr: "17:30",
			want:    17*time.Hour + 30*time.Minute,
			wantErr: false,
		},
		{
			name:    "empty string",
			timeStr: "",
			want:    0,
			wantErr: false,
		},
		{
			name:    "invalid format",
			timeStr: "9am",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseTimeOfDay(tt.timeStr)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseTimeOfDay() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("parseTimeOfDay() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsWithinWorkHours(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		time      time.Time
		workStart string
		workEnd   string
		want      bool
	}{
		{
			name:      "within work hours",
			time:      time.Date(2025, 1, 10, 14, 0, 0, 0, loc), // 2pm
			workStart: "09:00",
			workEnd:   "17:00",
			want:      true,
		},
		{
			name:      "before work hours",
			time:      time.Date(2025, 1, 10, 8, 0, 0, 0, loc), // 8am
			workStart: "09:00",
			workEnd:   "17:00",
			want:      false,
		},
		{
			name:      "after work hours",
			time:      time.Date(2025, 1, 10, 18, 0, 0, 0, loc), // 6pm
			workStart: "09:00",
			workEnd:   "17:00",
			want:      false,
		},
		{
			name:      "no work hours specified",
			time:      time.Date(2025, 1, 10, 3, 0, 0, 0, loc), // 3am
			workStart: "",
			workEnd:   "",
			want:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isWithinWorkHours(tt.time, tt.workStart, tt.workEnd)
			if got != tt.want {
				t.Errorf("isWithinWorkHours() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCalculateTimeSlots(t *testing.T) {
	tests := []struct {
		name     string
		date     time.Time
		zones    []ZoneConfig
		duration time.Duration
		want     int // expected number of slots
	}{
		{
			name: "1-hour slots - standard work hours",
			date: time.Date(2025, 1, 10, 0, 0, 0, 0, time.UTC),
			zones: []ZoneConfig{
				{
					Name:      "US Team",
					Timezone:  "America/New_York",
					WorkStart: "09:00",
					WorkEnd:   "17:00",
				},
				{
					Name:      "UK Team",
					Timezone:  "Europe/London",
					WorkStart: "08:00",
					WorkEnd:   "16:00",
				},
			},
			duration: time.Hour,
			want:     3, // 14:00-16:00 UTC (9:00-11:00 EST, 14:00-16:00 GMT)
		},
		{
			name: "30-minute slots - standard work hours",
			date: time.Date(2025, 1, 10, 0, 0, 0, 0, time.UTC),
			zones: []ZoneConfig{
				{
					Name:      "US Team",
					Timezone:  "America/New_York",
					WorkStart: "09:00",
					WorkEnd:   "17:00",
				},
				{
					Name:      "UK Team",
					Timezone:  "Europe/London",
					WorkStart: "08:00",
					WorkEnd:   "16:00",
				},
			},
			duration: 30 * time.Minute,
			want:     5, // Same time range but in 30-minute increments
		},
		{
			name: "global teams - extended hours",
			date: time.Date(2025, 1, 10, 0, 0, 0, 0, time.UTC),
			zones: []ZoneConfig{
				{
					Name:      "US West",
					Timezone:  "America/Los_Angeles",
					WorkStart: "06:00",
					WorkEnd:   "18:00",
				},
				{
					Name:      "US East",
					Timezone:  "America/New_York",
					WorkStart: "08:00",
					WorkEnd:   "20:00",
				},
				{
					Name:      "UK",
					Timezone:  "Europe/London",
					WorkStart: "08:00",
					WorkEnd:   "20:00",
				},
				{
					Name:      "India",
					Timezone:  "Asia/Kolkata",
					WorkStart: "10:00",
					WorkEnd:   "22:00",
				},
			},
			duration: 30 * time.Minute,
			want:     6, // 14:00-16:30 UTC
		},
		{
			name: "no overlap due to time difference",
			date: time.Date(2025, 1, 10, 0, 0, 0, 0, time.UTC),
			zones: []ZoneConfig{
				{
					Name:      "US West",
					Timezone:  "America/Los_Angeles",
					WorkStart: "09:00",
					WorkEnd:   "17:00",
				},
				{
					Name:      "India",
					Timezone:  "Asia/Kolkata",
					WorkStart: "09:00",
					WorkEnd:   "17:00",
				},
			},
			duration: time.Hour,
			want:     0, // No overlap possible with standard work hours
		},
		{
			name: "invalid timezone",
			date: time.Date(2025, 1, 10, 0, 0, 0, 0, time.UTC),
			zones: []ZoneConfig{
				{
					Name:      "Invalid",
					Timezone:  "Invalid/Timezone",
					WorkStart: "09:00",
					WorkEnd:   "17:00",
				},
				{
					Name:      "UK",
					Timezone:  "Europe/London",
					WorkStart: "09:00",
					WorkEnd:   "17:00",
				},
			},
			duration: time.Hour,
			want:     0, // Should return no slots due to invalid timezone
		},
		{
			name: "no work hours specified",
			date: time.Date(2025, 1, 10, 0, 0, 0, 0, time.UTC),
			zones: []ZoneConfig{
				{
					Name:     "US Team",
					Timezone: "America/New_York",
				},
				{
					Name:     "UK Team",
					Timezone: "Europe/London",
				},
			},
			duration: time.Hour,
			want:     24, // All hours should be available
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			slots := calculateTimeSlots(tt.date, tt.zones, tt.duration)
			if len(slots) != tt.want {
				t.Errorf("calculateTimeSlots() returned %d slots, want %d", len(slots), tt.want)
			}

			// Check slot spacing
			if len(slots) > 1 {
				slotSpacing := slots[1].Time.Sub(slots[0].Time)
				if slotSpacing != tt.duration {
					t.Errorf("Slot spacing = %v, want %v", slotSpacing, tt.duration)
				}
			}

			// Verify all slots show as available for valid timezones
			for _, slot := range slots {
				for zone := range slot.Available {
					if !slot.Available[zone] {
						t.Errorf("Slot %v marked as unavailable for zone %s", slot.Time, zone)
					}
				}
			}
		})
	}
}

func TestParseZoneConfig_EdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    ZoneConfig
		wantErr bool
	}{
		{
			name:    "empty string",
			input:   "",
			wantErr: true,
		},
		{
			name:    "invalid format - no separator",
			input:   "US Team",
			wantErr: true,
		},
		{
			name:    "invalid format - too many separators",
			input:   "US Team|America/New_York|09:00|17:00|extra",
			wantErr: true,
		},
		{
			name:  "trailing separator",
			input: "US Team|America/New_York|",
			want: ZoneConfig{
				Name:     "US Team",
				Timezone: "America/New_York",
			},
			wantErr: false,
		},
		{
			name:    "invalid work hours format",
			input:   "US Team|America/New_York|9am|5pm",
			wantErr: true,
		},
		{
			name:  "whitespace in fields",
			input: " US Team | America/New_York | 09:00 | 17:00 ",
			want: ZoneConfig{
				Name:      "US Team",
				Timezone:  "America/New_York",
				WorkStart: "09:00",
				WorkEnd:   "17:00",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseZoneConfig(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseZoneConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("parseZoneConfig() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseTimeOfDay_EdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		timeStr string
		want    time.Duration
		wantErr bool
	}{
		{
			name:    "invalid format - AM/PM",
			timeStr: "09:00 AM",
			wantErr: true,
		},
		{
			name:    "invalid format - single digit",
			timeStr: "9:00",
			wantErr: true,
		},
		{
			name:    "invalid hour",
			timeStr: "25:00",
			wantErr: true,
		},
		{
			name:    "invalid minute",
			timeStr: "12:60",
			wantErr: true,
		},
		{
			name:    "missing minute",
			timeStr: "12:",
			wantErr: true,
		},
		{
			name:    "missing hour",
			timeStr: ":30",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseTimeOfDay(tt.timeStr)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseTimeOfDay() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("parseTimeOfDay() = %v, want %v", got, tt.want)
			}
		})
	}
}
