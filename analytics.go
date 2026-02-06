package notifica

import (
	"context"
	"net/url"
	"strconv"
)

// AnalyticsService handles analytics operations.
type AnalyticsService struct {
	client *Client
}

// AnalyticsOverview represents summary metrics.
type AnalyticsOverview struct {
	Sent      int `json:"sent"`
	Delivered int `json:"delivered"`
	Failed    int `json:"failed"`
}

// ChannelStats represents per-channel statistics.
type ChannelStats struct {
	Channel   string `json:"channel"`
	Sent      int    `json:"sent"`
	Delivered int    `json:"delivered"`
	Failed    int    `json:"failed"`
}

// TimeseriesPoint represents a single data point in a timeseries.
type TimeseriesPoint struct {
	Timestamp string `json:"timestamp"`
	Sent      int    `json:"sent"`
	Delivered int    `json:"delivered"`
	Failed    int    `json:"failed"`
}

// TemplateStats represents usage statistics for a template.
type TemplateStats struct {
	TemplateID string `json:"template_id"`
	Name       string `json:"name"`
	Slug       string `json:"slug"`
	Channel    string `json:"channel"`
	Count      int    `json:"count"`
}

// Overview returns summary metrics for a period.
// Period can be "1h", "24h", "7d", or "30d" (default: "24h").
func (s *AnalyticsService) Overview(ctx context.Context, period string) (*AnalyticsOverview, error) {
	q := url.Values{}
	if period != "" {
		q.Set("period", period)
	}

	var resp struct {
		Data AnalyticsOverview `json:"data"`
	}
	if err := s.client.get(ctx, "/v1/analytics/overview", q, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ByChannel returns per-channel statistics.
func (s *AnalyticsService) ByChannel(ctx context.Context, period string) ([]ChannelStats, error) {
	q := url.Values{}
	if period != "" {
		q.Set("period", period)
	}

	var resp struct {
		Data []ChannelStats `json:"data"`
	}
	if err := s.client.get(ctx, "/v1/analytics/channels", q, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// TimeseriesParams are the optional parameters for the timeseries endpoint.
type TimeseriesParams struct {
	Period      string // "1h", "24h", "7d", "30d"
	Granularity string // "hour" or "day"
}

// Timeseries returns time-bucketed analytics data.
func (s *AnalyticsService) Timeseries(ctx context.Context, params *TimeseriesParams) ([]TimeseriesPoint, error) {
	q := url.Values{}
	if params != nil {
		if params.Period != "" {
			q.Set("period", params.Period)
		}
		if params.Granularity != "" {
			q.Set("granularity", params.Granularity)
		}
	}

	var resp struct {
		Data []TimeseriesPoint `json:"data"`
	}
	if err := s.client.get(ctx, "/v1/analytics/timeseries", q, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// TopTemplatesParams are the optional parameters for the top templates endpoint.
type TopTemplatesParams struct {
	Period string
	Limit  int
}

// TopTemplates returns the most-used templates.
func (s *AnalyticsService) TopTemplates(ctx context.Context, params *TopTemplatesParams) ([]TemplateStats, error) {
	q := url.Values{}
	if params != nil {
		if params.Period != "" {
			q.Set("period", params.Period)
		}
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
	}

	var resp struct {
		Data []TemplateStats `json:"data"`
	}
	if err := s.client.get(ctx, "/v1/analytics/templates", q, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
