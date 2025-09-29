# Subscription Identifier

A CLI tool that analyzes websites to identify subscription models and extract pricing information.

## Features

- Interactive file selector for CSV and Excel files
- Automatic website analysis for subscription models
- Price extraction from websites
- Updates existing files with analysis results

## Installation

### Build from source

```bash
make build
```

### Build universal binary for macOS

```bash
make build-mac-universal
```

## Usage

### Interactive Mode

Simply place the executable in a folder with your CSV/Excel files and double-click it (or run from terminal):

```bash
./subscription_identificator
```

Use arrow keys to select a file and press Enter to process it.

### Command-line Mode

You can also specify a file directly:

```bash
./subscription_identificator yourfile.csv
```

## File Format

Your CSV or Excel file should have domains in the first column. The tool will:
- Add subscription status to column 2
- Add extracted prices to columns 3+

Example input:
```
Domain
github.com
spotify.com
netflix.com
```

Example output:
```
Domain,Subscription Status,Price 1,Price 2
github.com,Yes - Subscription Model,$16,$0.18
spotify.com,No - Not a subscription,,
netflix.com,Yes - Subscription Model,$7.99,$24.99
```

## Building

```bash
# Install dependencies
make deps

# Build for current platform
make build

# Clean build files
make clean
```