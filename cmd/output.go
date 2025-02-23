package cmd

import (
	"fmt"
	"strings"
	"time"
)

type Formatter interface {
	Header(zones []ZoneConfig)
	Separator(zones []ZoneConfig)
	Row(slot TimeSlot, zones []ZoneConfig)
}

type TableFormatter struct{}

func (f *TableFormatter) Header(zones []ZoneConfig) {
	fmt.Printf("%-12s", "Time (UTC)")
	for _, zone := range zones {
		fmt.Printf(" | %-12s", zone.Name)
	}
	fmt.Println()
}

func (f *TableFormatter) Separator(zones []ZoneConfig) {
	fmt.Print(strings.Repeat("-", 12))
	for range zones {
		fmt.Print("-+-" + strings.Repeat("-", 12))
	}
	fmt.Println()
}

func (f *TableFormatter) Row(slot TimeSlot, zones []ZoneConfig) {
	fmt.Printf("%-12s", slot.Time.Format("15:04"))

	for _, zone := range zones {
		loc, err := time.LoadLocation(zone.Timezone)
		if err != nil {
			fmt.Printf(" | %-12s", "Invalid TZ")
			continue
		}

		localTime := slot.Time.In(loc)
		available := slot.Available[zone.Name]
		status := "✓"
		if !available {
			status = "✗"
		}
		fmt.Printf(" | %s%s", localTime.Format("15:04"), status)
	}
	fmt.Println()
}

type MarkdownFormatter struct{}

func (f *MarkdownFormatter) Header(zones []ZoneConfig) {
	fmt.Print("| UTC")
	for _, zone := range zones {
		fmt.Printf(" | %s", zone.Name)
	}
	fmt.Println(" |")
}

func (f *MarkdownFormatter) Separator(zones []ZoneConfig) {
	fmt.Print("| ---")
	for range zones {
		fmt.Print(" | ---")
	}
	fmt.Println(" |")
}

func (f *MarkdownFormatter) Row(slot TimeSlot, zones []ZoneConfig) {
	fmt.Printf("| %s", slot.Time.Format("15:04"))
	for _, zone := range zones {
		loc, err := time.LoadLocation(zone.Timezone)
		if err != nil {
			fmt.Print(" | Invalid TZ")
			continue
		}
		localTime := slot.Time.In(loc)
		available := slot.Available[zone.Name]
		status := "✓"
		if !available {
			status = "✗"
		}
		fmt.Printf(" | %s%s", localTime.Format("15:04"), status)
	}
	fmt.Println(" |")
}

type CSVFormatter struct{}

func (f *CSVFormatter) Header(zones []ZoneConfig) {
	fmt.Printf("UTC,Available")
	for _, zone := range zones {
		fmt.Printf(",%s", zone.Name)
	}
	fmt.Println()
}

func (f *CSVFormatter) Separator(zones []ZoneConfig) {
	// No separator for CSV
}

func (f *CSVFormatter) Row(slot TimeSlot, zones []ZoneConfig) {
	allAvailable := true
	for _, available := range slot.Available {
		if !available {
			allAvailable = false
			break
		}
	}

	fmt.Printf("%s,%s", slot.Time.Format("15:04"), map[bool]string{true: "✓", false: "✗"}[allAvailable])

	for _, zone := range zones {
		loc, err := time.LoadLocation(zone.Timezone)
		if err != nil {
			fmt.Printf(",Invalid TZ")
			continue
		}

		localTime := slot.Time.In(loc)
		available := slot.Available[zone.Name]
		status := "✓"
		if !available {
			status = "✗"
		}
		fmt.Printf(",%s%s", localTime.Format("15:04"), status)
	}
	fmt.Println()
}

func outputTable(slots []TimeSlot, zones []ZoneConfig) {
	// Header
	fmt.Printf("%-12s", "Time (UTC)")
	for _, zone := range zones {
		fmt.Printf(" | %-12s", zone.Name)
	}
	fmt.Println()

	// Separator
	fmt.Print(strings.Repeat("-", 12))
	for range zones {
		fmt.Print("-+-" + strings.Repeat("-", 12))
	}
	fmt.Println()

	// Time slots
	for _, slot := range slots {
		fmt.Printf("%-12s", slot.Time.Format("15:04"))

		for _, zone := range zones {
			loc, err := time.LoadLocation(zone.Timezone)
			if err != nil {
				fmt.Printf(" | %-12s", "Invalid TZ")
				continue
			}

			localTime := slot.Time.In(loc)
			available := slot.Available[zone.Name]
			status := "✓"
			if !available {
				status = "✗"
			}
			fmt.Printf(" | %s%s", localTime.Format("15:04"), status)
		}
		fmt.Println()
	}
}

func outputMarkdown(slots []TimeSlot, zones []ZoneConfig) {
	// Header
	fmt.Print("| UTC")
	for _, zone := range zones {
		fmt.Printf(" | %s", zone.Name)
	}
	fmt.Println(" |")

	// Separator
	fmt.Print("| ---")
	for range zones {
		fmt.Print(" | ---")
	}
	fmt.Println(" |")

	// Time slots
	for _, slot := range slots {
		fmt.Printf("| %s", slot.Time.Format("15:04"))
		for _, zone := range zones {
			loc, err := time.LoadLocation(zone.Timezone)
			if err != nil {
				fmt.Print(" | Invalid TZ")
				continue
			}
			localTime := slot.Time.In(loc)
			available := slot.Available[zone.Name]
			status := "✓"
			if !available {
				status = "✗"
			}
			fmt.Printf(" | %s%s", localTime.Format("15:04"), status)
		}
		fmt.Println(" |")
	}
}

func outputCSV(slots []TimeSlot, zones []ZoneConfig) {
	// Header
	fmt.Printf("UTC,Available")
	for _, zone := range zones {
		fmt.Printf(",%s", zone.Name)
	}
	fmt.Println()

	// Time slots
	for _, slot := range slots {
		allAvailable := true
		for _, available := range slot.Available {
			if !available {
				allAvailable = false
				break
			}
		}

		fmt.Printf("%s,%s", slot.Time.Format("15:04"), map[bool]string{true: "✓", false: "✗"}[allAvailable])
		for _, zone := range zones {
			loc, err := time.LoadLocation(zone.Timezone)
			if err != nil {
				fmt.Print(",Invalid TZ")
				continue
			}
			localTime := slot.Time.In(loc)
			available := slot.Available[zone.Name]
			status := "✓"
			if !available {
				status = "✗"
			}
			fmt.Printf(",%s%s", localTime.Format("15:04"), status)
		}
		fmt.Println()
	}
}
