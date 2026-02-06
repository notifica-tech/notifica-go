# notifica-go

Official Go SDK for the [Notifica](https://notifica.com.br) API.

## Installation

```bash
go get github.com/notifica-tech/notifica-go
```

Requires Go 1.21+.

## Quick Start

```go
package main

import (
	"context"
	"fmt"
	"log"

	notifica "github.com/notifica-tech/notifica-go"
)

func main() {
	client := notifica.NewClient("nk_live_...")

	// Send an email notification
	n, err := client.Notifications.Send(context.Background(), &notifica.SendNotificationParams{
		Channel:    notifica.ChannelEmail,
		Recipient:  "user@example.com",
		TemplateID: "welcome-email",
		Payload:    map[string]any{"name": "Maria"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Notification sent:", n.ID)
}
```

## Usage

### Client Configuration

```go
// Default client
client := notifica.NewClient("nk_live_...")

// Custom base URL (for self-hosted or staging)
client := notifica.NewClient("nk_live_...", notifica.WithBaseURL("https://api.staging.notifica.com.br"))

// Custom HTTP client
client := notifica.NewClient("nk_live_...", notifica.WithHTTPClient(&http.Client{
    Timeout: 60 * time.Second,
}))
```

### Notifications

```go
// Send a notification with idempotency key
n, err := client.Notifications.Send(ctx, &notifica.SendNotificationParams{
    Channel:        notifica.ChannelSMS,
    Recipient:      "+5511999999999",
    Payload:        map[string]any{"code": "123456"},
    TemplateID:     "verification-code",
    IdempotencyKey: "unique-request-id",
})

// List notifications with filters
page, err := client.Notifications.List(ctx, &notifica.ListNotificationsParams{
    Status:  notifica.StatusDelivered,
    Channel: notifica.ChannelEmail,
    Limit:   50,
})

// Get a notification with delivery attempts
n, err := client.Notifications.Get(ctx, "notification-id")

// List delivery attempts
attempts, err := client.Notifications.ListAttempts(ctx, "notification-id")
```

### Subscribers

```go
// Create or upsert a subscriber
sub, err := client.Subscribers.Create(ctx, &notifica.CreateSubscriberParams{
    ExternalID: "user-123",
    Email:      "user@example.com",
    Name:       "Maria Silva",
    Phone:      "+5511999999999",
    CustomProperties: map[string]any{
        "plan": "pro",
    },
})

// List subscribers with search
page, err := client.Subscribers.List(ctx, &notifica.ListSubscribersParams{
    Search: "maria",
    Limit:  20,
})

// Update a subscriber
sub, err := client.Subscribers.Update(ctx, "subscriber-id", &notifica.UpdateSubscriberParams{
    Name: notifica.String("Maria Santos"),
})

// Delete a subscriber (LGPD-compliant soft delete)
err := client.Subscribers.Delete(ctx, "subscriber-id")

// Manage notification preferences
prefs, err := client.Subscribers.GetPreferences(ctx, "subscriber-id")

prefs, err = client.Subscribers.SetPreferences(ctx, "subscriber-id", &notifica.SetPreferencesParams{
    Preferences: []notifica.PreferenceInput{
        {Category: "marketing", Channel: "email", Enabled: false},
    },
})

// Bulk import subscribers
result, err := client.Subscribers.BulkImport(ctx, &notifica.BulkImportParams{
    Subscribers: []notifica.CreateSubscriberParams{
        {ExternalID: "user-1", Email: "a@example.com"},
        {ExternalID: "user-2", Email: "b@example.com"},
    },
})
```

### Templates

```go
// Create a template
tmpl, err := client.Templates.Create(ctx, &notifica.CreateTemplateParams{
    Channel: notifica.ChannelEmail,
    Slug:    "welcome",
    Name:    "Welcome Email",
    Content: "Hello {{name}}, welcome!",
    Status:  notifica.TemplateStatusPublished,
})

// List templates by channel
templates, err := client.Templates.List(ctx, &notifica.ListTemplatesParams{
    Channel: notifica.ChannelEmail,
})

// Preview a template with sample data
preview, err := client.Templates.Preview(ctx, "template-id", &notifica.PreviewParams{
    Variables: map[string]any{"name": "Maria"},
})

// Validate template syntax
result, err := client.Templates.Validate(ctx, "template-id")
```

### Workflows

```go
// Create a workflow
wf, err := client.Workflows.Create(ctx, &notifica.CreateWorkflowParams{
    Slug: "onboarding",
    Name: "Onboarding Flow",
    Steps: []map[string]any{
        {"type": "send", "channel": "email", "template": "welcome"},
        {"type": "delay", "duration": "24h"},
        {"type": "send", "channel": "email", "template": "getting-started"},
    },
})

// Trigger a workflow
run, err := client.Workflows.Trigger(ctx, "onboarding", &notifica.TriggerWorkflowParams{
    Recipient: "user-123",
    Data:      map[string]any{"name": "Maria"},
})

// Check workflow run status
run, err := client.Workflows.GetRun(ctx, "run-id")

// Cancel a running workflow
run, err := client.Workflows.CancelRun(ctx, "run-id")
```

### Webhooks

```go
// Create a webhook (secret is only returned here)
wh, err := client.Webhooks.Create(ctx, &notifica.CreateWebhookParams{
    URL:    "https://example.com/webhooks/notifica",
    Events: []string{"notification.sent", "notification.delivered", "notification.failed"},
})
fmt.Println("Signing secret:", wh.Secret)

// List webhook deliveries
deliveries, err := client.Webhooks.ListDeliveries(ctx, "webhook-id", &notifica.ListDeliveriesParams{
    Limit: 50,
})

// Send a test event
err := client.Webhooks.Test(ctx, "webhook-id")
```

### Sending Domains

```go
// Register a domain
domain, err := client.Domains.Create(ctx, &notifica.CreateDomainParams{
    Domain: "mail.example.com",
})

// Verify DNS records
domain, err = client.Domains.Verify(ctx, domain.ID)

// Check domain health
health, err := client.Domains.CheckHealth(ctx, domain.ID)
```

### Analytics

```go
// Get overview metrics
overview, err := client.Analytics.Overview(ctx, "7d")

// Get per-channel stats
stats, err := client.Analytics.ByChannel(ctx, "30d")

// Get timeseries data
ts, err := client.Analytics.Timeseries(ctx, &notifica.TimeseriesParams{
    Period:      "7d",
    Granularity: "day",
})

// Get top templates
top, err := client.Analytics.TopTemplates(ctx, &notifica.TopTemplatesParams{
    Period: "30d",
    Limit:  5,
})
```

### In-App Notifications

```go
// List in-app notifications for a subscriber
notifications, err := client.InApp.List(ctx, "subscriber-id", &notifica.ListInAppParams{
    UnreadOnly: true,
    Limit:      20,
})

// Mark as read
err := client.InApp.MarkRead(ctx, "subscriber-id", "notification-id")

// Mark all as read
err = client.InApp.MarkAllRead(ctx, "subscriber-id")

// Get unread count
count, err := client.InApp.GetUnreadCount(ctx, "subscriber-id")
```

## Error Handling

```go
n, err := client.Notifications.Send(ctx, params)
if err != nil {
    if notifica.IsValidationError(err) {
        // Handle 422: inspect err.(*notifica.Error).Details
    }
    if notifica.IsRateLimited(err) {
        // Handle 429: back off and retry
    }
    if notifica.IsNotFound(err) {
        // Handle 404
    }

    // Access full error details
    var apiErr *notifica.Error
    if errors.As(err, &apiErr) {
        fmt.Println(apiErr.Code, apiErr.Message, apiErr.Details)
    }
}
```

## Helpers

```go
// String returns a pointer to a string (useful for optional fields)
name := notifica.String("Maria")

// Bool returns a pointer to a bool
active := notifica.Bool(true)
```

## License

MIT
