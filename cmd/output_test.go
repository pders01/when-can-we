package cmd

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func captureOutput(f func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	f()

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

func TestOutputTable(t *testing.T) {
	date := time.Date(2025, 1, 10, 14, 0, 0, 0, time.UTC)
	slots := []TimeSlot{
		{
			Time: date,
			Available: map[string]bool{
				"US Team": true,
				"UK Team": true,
			},
		},
	}
	zones := []ZoneConfig{
		{
			Name:      "US Team",
			Timezone:  "America/New_York",
			WorkStart: "9:00",
			WorkEnd:   "17:00",
		},
		{
			Name:      "UK Team",
			Timezone:  "Europe/London",
			WorkStart: "8:00",
			WorkEnd:   "16:00",
		},
	}

	output := captureOutput(func() {
		outputTable(slots, zones)
	})

	// Check header
	if !strings.Contains(output, "Time (UTC)") {
		t.Error("Table header missing UTC time column")
	}
	if !strings.Contains(output, "US Team") || !strings.Contains(output, "UK Team") {
		t.Error("Table header missing team columns")
	}

	// Check time formats
	if !strings.Contains(output, "14:00") { // UTC time
		t.Error("UTC time not properly formatted")
	}
	if !strings.Contains(output, "09:00") { // US time
		t.Error("US time not properly formatted")
	}
	if !strings.Contains(output, "14:00") { // UK time
		t.Error("UK time not properly formatted")
	}

	// Check availability markers
	if !strings.Contains(output, "✓") {
		t.Error("Availability marker missing")
	}
}

func TestOutputCSV(t *testing.T) {
	date := time.Date(2025, 1, 10, 14, 0, 0, 0, time.UTC)
	slots := []TimeSlot{
		{
			Time: date,
			Available: map[string]bool{
				"US Team": true,
				"UK Team": true,
			},
		},
	}
	zones := []ZoneConfig{
		{
			Name:      "US Team",
			Timezone:  "America/New_York",
			WorkStart: "9:00",
			WorkEnd:   "17:00",
		},
		{
			Name:      "UK Team",
			Timezone:  "Europe/London",
			WorkStart: "8:00",
			WorkEnd:   "16:00",
		},
	}

	output := captureOutput(func() {
		outputCSV(slots, zones)
	})

	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) != 2 {
		t.Errorf("Expected 2 lines (header + data), got %d", len(lines))
	}

	// Check header
	header := lines[0]
	expectedHeaders := []string{"UTC", "Available", "US Team", "UK Team"}
	for _, h := range expectedHeaders {
		if !strings.Contains(header, h) {
			t.Errorf("Header missing %s", h)
		}
	}

	// Check data
	data := lines[1]
	expectedData := []string{"14:00", "✓", "09:00", "14:00"}
	for _, d := range expectedData {
		if !strings.Contains(data, d) {
			t.Errorf("Data missing %s", d)
		}
	}
}

func TestOutputMarkdown(t *testing.T) {
	date := time.Date(2025, 1, 10, 14, 0, 0, 0, time.UTC)
	slots := []TimeSlot{
		{
			Time: date,
			Available: map[string]bool{
				"US Team": true,
				"UK Team": true,
			},
		},
	}
	zones := []ZoneConfig{
		{
			Name:      "US Team",
			Timezone:  "America/New_York",
			WorkStart: "9:00",
			WorkEnd:   "17:00",
		},
		{
			Name:      "UK Team",
			Timezone:  "Europe/London",
			WorkStart: "8:00",
			WorkEnd:   "16:00",
		},
	}

	output := captureOutput(func() {
		outputMarkdown(slots, zones)
	})

	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) != 3 {
		t.Errorf("Expected 3 lines (header + separator + data), got %d", len(lines))
	}

	// Check header
	header := lines[0]
	expectedHeaders := []string{"UTC", "US Team", "UK Team"}
	for _, h := range expectedHeaders {
		if !strings.Contains(header, h) {
			t.Errorf("Header missing %s", h)
		}
	}

	// Check separator
	separator := lines[1]
	if !strings.Contains(separator, "---") {
		t.Error("Markdown separator missing")
	}

	// Check data
	data := lines[2]
	expectedData := []string{"14:00", "09:00", "14:00", "✓"}
	for _, d := range expectedData {
		if !strings.Contains(data, d) {
			t.Errorf("Data missing %s", d)
		}
	}

	// Check markdown table syntax
	for _, line := range lines {
		if !strings.HasPrefix(line, "|") || !strings.HasSuffix(line, "|") {
			t.Error("Invalid markdown table syntax")
		}
	}
}
