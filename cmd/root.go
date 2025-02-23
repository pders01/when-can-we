package cmd

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile  string
	date     string
	format   string
	duration string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "when-can-we",
	Short: "Find optimal meeting times across different timezones",
	Long: `when-can-we helps you find the best time for meetings across different timezones.
It considers work hours for each timezone and helps you find time slots that work for everyone.

Example:
  when-can-we "US Team|America/New_York|9:00|17:00" "UK Team|Europe/London|8:00|16:00"
  echo "US Team|America/New_York|9:00|17:00" | when-can-we`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Parse duration
		slotDuration, err := time.ParseDuration(duration)
		if err != nil {
			return fmt.Errorf("invalid duration format: %v", err)
		}
		if slotDuration < time.Minute {
			return fmt.Errorf("duration must be at least 1 minute")
		}

		// Parse date
		targetDate, err := time.Parse("2006-01-02", date)
		if err != nil {
			return fmt.Errorf("invalid date format: %v", err)
		}

		var zones []ZoneConfig
		if len(args) > 0 {
			// Parse from command line arguments
			for _, arg := range args {
				config, err := parseZoneConfig(arg)
				if err != nil {
					return fmt.Errorf("error parsing zone config: %v", err)
				}
				zones = append(zones, config)
			}
		} else {
			// Read from STDIN
			scanner := bufio.NewScanner(os.Stdin)
			for scanner.Scan() {
				line := scanner.Text()
				if line == "" {
					continue
				}
				config, err := parseZoneConfig(line)
				if err != nil {
					return fmt.Errorf("error parsing zone config: %v", err)
				}
				zones = append(zones, config)
			}
			if err := scanner.Err(); err != nil {
				return fmt.Errorf("error reading input: %v", err)
			}
		}

		if len(zones) == 0 {
			return fmt.Errorf("no zone configurations provided")
		}

		// Calculate time slots
		slots := calculateTimeSlots(targetDate, zones, slotDuration)

		// Output results
		switch format {
		case "csv":
			outputCSV(slots, zones)
		case "markdown":
			outputMarkdown(slots, zones)
		default:
			outputTable(slots, zones)
		}

		return nil
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.when-can-we.yaml)")
	rootCmd.Flags().StringVarP(&date, "date", "d", time.Now().Format("2006-01-02"), "date to find slots for (YYYY-MM-DD)")
	rootCmd.Flags().StringVarP(&format, "format", "f", "table", "output format (table, markdown, csv)")
	rootCmd.Flags().StringVarP(&duration, "time", "t", "30m", "time slot duration (e.g., 30m, 1h)")
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		// Search config in home directory with name ".when-can-we" (without extension).
		viper.AddConfigPath(home)
		viper.SetConfigType("yaml")
		viper.SetConfigName(".when-can-we")
	}

	viper.AutomaticEnv() // read in environment variables that match

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}
