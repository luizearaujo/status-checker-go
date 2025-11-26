# Status Sentinel (or the name you choose)

Tool in **Go** to monitor and evaluate status pages of different services.  
The program consumes JSONs from status pages (like Cloudflare) and automatically identifies health indicators, failures, and real-time updates.

## 🛠️ JSON Structure

Example of consumed response:

```json
{
  "page": {
    "id": "yh6f0r4529hb",
    "name": "Cloudflare",
    "url": "https://www.cloudflarestatus.com",
    "time_zone": "Etc/UTC",
    "updated_at": "2025-11-18T14:55:40.662Z"
  },
  "status": {
    "indicator": "major",
    "description": "Partial System Outage"
  }
}
```

## 🚀 Installation

To install the tool, you need to have Go installed on your machine. Then, run:

```bash
go get github.com/luizearaujo/status-checker-go
```

## 📦 Usage

To run the tool, use the following command:

```bash
go run main.go
```

## 📬 Notifications

The tool sends notifications to Microsoft Teams via a configured webhook. Make sure to replace `MS_TEAMS_WEBHOOK_URL_HERE` with your webhook URL.

## 📅 Execution Interval

The tool checks the status every 5 seconds.
