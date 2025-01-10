package cmd

import "time"

// ZoneConfig represents a timezone configuration with work hours
type ZoneConfig struct {
	Name      string
	Timezone  string
	WorkStart string
	WorkEnd   string
}

// TimeSlot represents a time slot and its availability for each zone
type TimeSlot struct {
	Time      time.Time
	Available map[string]bool // Availability per zone
}
