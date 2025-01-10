package cmd

import (
	"fmt"
	"strings"
	"time"
)

func parseZoneConfig(input string) (ZoneConfig, error) {
	parts := strings.Split(input, "|")
	if len(parts) < 2 || len(parts) > 4 {
		return ZoneConfig{}, fmt.Errorf("invalid zone config format: %s", input)
	}

	// Trim whitespace from all parts
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}

	config := ZoneConfig{
		Name:     parts[0],
		Timezone: parts[1],
	}

	if len(parts) == 4 {
		// Validate time format
		if _, err := parseTimeOfDay(parts[2]); err != nil {
			return ZoneConfig{}, fmt.Errorf("invalid work start time: %s", parts[2])
		}
		if _, err := parseTimeOfDay(parts[3]); err != nil {
			return ZoneConfig{}, fmt.Errorf("invalid work end time: %s", parts[3])
		}
		config.WorkStart = parts[2]
		config.WorkEnd = parts[3]
	}

	return config, nil
}

func parseTimeOfDay(timeStr string) (time.Duration, error) {
	timeStr = strings.TrimSpace(timeStr)
	if timeStr == "" {
		return 0, nil
	}

	// Ensure format is HH:MM with two digits for hours
	if !strings.Contains(timeStr, ":") {
		return 0, fmt.Errorf("invalid time format: must be HH:MM")
	}
	parts := strings.Split(timeStr, ":")
	if len(parts) != 2 {
		return 0, fmt.Errorf("invalid time format: must be HH:MM")
	}
	if len(parts[0]) != 2 {
		return 0, fmt.Errorf("invalid time format: hour must be two digits")
	}
	if len(parts[1]) != 2 {
		return 0, fmt.Errorf("invalid time format: minute must be two digits")
	}

	t, err := time.Parse("15:04", timeStr)
	if err != nil {
		return 0, fmt.Errorf("invalid time format: %v", err)
	}

	if t.Hour() > 23 || t.Minute() > 59 {
		return 0, fmt.Errorf("invalid time: hour must be 00-23, minute must be 00-59")
	}

	return time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute, nil
}

func isWithinWorkHours(t time.Time, start, end string) bool {
	if start == "" || end == "" {
		return true // If no work hours specified, always available
	}

	startDur, err := parseTimeOfDay(start)
	if err != nil {
		return false
	}
	endDur, err := parseTimeOfDay(end)
	if err != nil {
		return false
	}

	timeOfDay := time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute
	return timeOfDay >= startDur && timeOfDay <= endDur
}

func calculateTimeSlots(date time.Time, zones []ZoneConfig, slotDuration time.Duration) []TimeSlot {
	var slots []TimeSlot
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	for t := startOfDay; t.Before(endOfDay); t = t.Add(slotDuration) {
		slot := TimeSlot{
			Time:      t,
			Available: make(map[string]bool),
		}

		allAvailable := true
		for _, zone := range zones {
			loc, err := time.LoadLocation(zone.Timezone)
			if err != nil {
				allAvailable = false
				continue
			}

			localTime := t.In(loc)
			available := isWithinWorkHours(localTime, zone.WorkStart, zone.WorkEnd)
			slot.Available[zone.Name] = available
			if !available {
				allAvailable = false
			}
		}

		// Only add slots where everyone is available
		if allAvailable {
			slots = append(slots, slot)
		}
	}

	return slots
}
