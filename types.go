package notifica

import (
	"encoding/json"
	"time"
)

// Channel represents a notification delivery channel.
type Channel string

const (
	ChannelEmail    Channel = "email"
	ChannelSMS      Channel = "sms"
	ChannelWhatsApp Channel = "whatsapp"
	ChannelInApp    Channel = "in_app"
	ChannelPush     Channel = "push"
)

// NotificationStatus represents the delivery status of a notification.
type NotificationStatus string

const (
	StatusPending   NotificationStatus = "pending"
	StatusAccepted  NotificationStatus = "accepted"
	StatusSent      NotificationStatus = "sent"
	StatusDelivered NotificationStatus = "delivered"
	StatusFailed    NotificationStatus = "failed"
)

// TemplateStatus represents the status of a template.
type TemplateStatus string

const (
	TemplateStatusDraft     TemplateStatus = "draft"
	TemplateStatusPublished TemplateStatus = "published"
)

// DomainStatus represents the verification status of a sending domain.
type DomainStatus string

const (
	DomainStatusPending  DomainStatus = "pending"
	DomainStatusVerified DomainStatus = "verified"
)

// Timestamp is a time.Time that unmarshals from ISO 8601 JSON strings.
type Timestamp struct {
	time.Time
}

func (t *Timestamp) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	parsed, err := time.Parse(time.RFC3339, s)
	if err != nil {
		parsed, err = time.Parse("2006-01-02T15:04:05", s)
		if err != nil {
			return err
		}
	}
	t.Time = parsed
	return nil
}

// CursorPage represents a cursor-paginated response.
type CursorPage[T any] struct {
	Data []T        `json:"data"`
	Meta CursorMeta `json:"meta"`
}

// CursorMeta contains cursor pagination metadata.
type CursorMeta struct {
	Cursor     *string `json:"cursor"`
	HasMore    bool    `json:"has_more"`
	TotalCount *int    `json:"total_count,omitempty"`
}

// OffsetPage represents an offset-paginated response.
type OffsetPage[T any] struct {
	Data  []T `json:"data"`
	Total int `json:"total"`
}
