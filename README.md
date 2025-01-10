# when-can-we

A CLI tool to find optimal meeting times across different timezones, considering work hours.

## Installation

```bash
go install github.com/yourusername/when-can-we@latest
```

Or clone and build:
```bash
git clone https://github.com/yourusername/when-can-we.git
cd when-can-we
go build
```

## Usage

The tool accepts timezone configurations either as command-line arguments or from STDIN. Each timezone configuration follows the format:

```
Name|Timezone|WorkStart|WorkEnd
```

Where:
- `Name`: A friendly name for the timezone (e.g., "US Team")
- `Timezone`: IANA timezone name (e.g., "America/New_York")
- `WorkStart`: Work hours start time in 24h format (e.g., "09:00")
- `WorkEnd`: Work hours end time in 24h format (e.g., "17:00")

### Command Line Arguments

```bash
# Basic usage with command line arguments
when-can-we "US Team|America/New_York|9:00|17:00" "UK Team|Europe/London|8:00|16:00"

# Specify a different date
when-can-we --date "2025-01-15" "US Team|America/New_York|9:00|17:00" "UK Team|Europe/London|8:00|16:00"

# Output in CSV format
when-can-we --format csv "US Team|America/New_York|9:00|17:00" "UK Team|Europe/London|8:00|16:00"
```

### STDIN Input

You can also pipe timezone configurations from a file or another command:

```bash
# Using a file
cat timezones.txt | when-can-we

# Manual input (press Ctrl+D when done)
when-can-we << EOF
US Team|America/New_York|9:00|17:00
UK Team|Europe/London|8:00|16:00
EOF
```

## Output Formats

### Table Format (default)
```
Time (UTC)          | US Team             | UK Team             
--------------------+--------------------+--------------------
14:00               | 09:00             ✓| 14:00             ✓
15:00               | 10:00             ✓| 15:00             ✓
16:00               | 11:00             ✓| 16:00             ✓
```

### CSV Format
```
UTC,Available,US Team,UK Team
14:00,✓,09:00 ✓,14:00 ✓
15:00,✓,10:00 ✓,15:00 ✓
16:00,✓,11:00 ✓,16:00 ✓
```

## License

MIT License
