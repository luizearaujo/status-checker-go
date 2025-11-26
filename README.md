# Status Checker Go

## Overview

This application is a status checker tool written in **Go**. It monitors the status of various services by consuming JSON data from their status pages. The tool is designed to automatically identify health indicators, failures, and real-time updates.

## Features

- Monitors status pages of different services.
- Sends notifications to Microsoft Teams.
- Configurable execution interval.

## Installation

To install the application, ensure you have Go installed on your machine. Then, run:

```bash
go get github.com/luizearaujo/status-checker-go
```

## Configuration

Before running the application, you need to set the `webhookURL` constant in `main.go` to your Microsoft Teams webhook URL:

```go
const webhookURL = "YOUR_WEBHOOK_URL_HERE"
```

## Usage

To run the application, use the following command:

```bash
go run main.go
```

## Execution Interval

The application checks the status every 5 seconds. You can modify the `executionInterval` constant in `main.go` to change this interval.

## JSON Structure

The application consumes JSON responses from status pages. Here is an example of the expected JSON structure:

```json
{
  "page": {
    "id": "example_id",
    "name": "Example Service",
    "url": "https://example.com/status",
    "time_zone": "Etc/UTC",
    "updated_at": "2025-11-18T14:55:40.662Z"
  },
  "status": {
    "indicator": "minor",
    "description": "All systems operational"
  }
}
```

## Contributing

Contributions are welcome! Please submit a pull request or open an issue for any suggestions or improvements.

## License

This project is licensed under the MIT License.
