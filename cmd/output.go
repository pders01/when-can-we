package cmd

import (
	"fmt"
	"strings"
	"time"
)

func outputTable(slots []TimeSlot, zones []ZoneConfig) {
	// Header
	fmt.Printf("%-20s", "Time (UTC)")
	for _, zone := range zones {
		fmt.Printf("| %-20s", zone.Name)
	}
	fmt.Println()

	// Separator
	for i := 0; i <= len(zones); i++ {
		fmt.Print(strings.Repeat("-", 20))
		if i < len(zones) {
			fmt.Print("+")
		}
	}
	fmt.Println()

	// Time slots
	for _, slot := range slots {
		fmt.Printf("%-20s", slot.Time.Format("15:04"))

		for _, zone := range zones {
			loc, err := time.LoadLocation(zone.Timezone)
			if err != nil {
				fmt.Printf("| %-20s", "Invalid TZ")
				continue
			}

			localTime := slot.Time.In(loc)
			available := slot.Available[zone.Name]
			status := "✓"
			if !available {
				status = "✗"
			}
			fmt.Printf("| %-18s%s", localTime.Format("15:04"), status)
		}
		fmt.Println()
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
				fmt.Printf(",Invalid TZ")
				continue
			}

			localTime := slot.Time.In(loc)
			available := slot.Available[zone.Name]
			status := "✓"
			if !available {
				status = "✗"
			}
			fmt.Printf(",%s %s", localTime.Format("15:04"), status)
		}
		fmt.Println()
	}
}
