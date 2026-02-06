package notifica

import (
	"encoding/json"
	"testing"
	"time"
)

func TestTimestampUnmarshal(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  time.Time
	}{
		{
			name:  "RFC3339",
			input: `"2025-06-15T10:30:00Z"`,
			want:  time.Date(2025, 6, 15, 10, 30, 0, 0, time.UTC),
		},
		{
			name:  "without timezone",
			input: `"2025-06-15T10:30:00"`,
			want:  time.Date(2025, 6, 15, 10, 30, 0, 0, time.UTC),
		},
		{
			name:  "RFC3339 with offset",
			input: `"2025-06-15T10:30:00+03:00"`,
			want:  time.Date(2025, 6, 15, 10, 30, 0, 0, time.FixedZone("", 3*3600)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ts Timestamp
			if err := json.Unmarshal([]byte(tt.input), &ts); err != nil {
				t.Fatal(err)
			}
			if !ts.Time.Equal(tt.want) {
				t.Errorf("got %v, want %v", ts.Time, tt.want)
			}
		})
	}
}

func TestTimestampUnmarshalNull(t *testing.T) {
	var ts Timestamp
	if err := json.Unmarshal([]byte("null"), &ts); err != nil {
		t.Fatal(err)
	}
	if !ts.Time.IsZero() {
		t.Errorf("expected zero time for null, got %v", ts.Time)
	}
}

func TestCursorPageUnmarshal(t *testing.T) {
	input := `{
		"data": [{"id": "n1"}, {"id": "n2"}],
		"meta": {"cursor": "abc", "has_more": true}
	}`

	type item struct {
		ID string `json:"id"`
	}

	var page CursorPage[item]
	if err := json.Unmarshal([]byte(input), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 2 {
		t.Errorf("expected 2 items, got %d", len(page.Data))
	}
	if !page.Meta.HasMore {
		t.Error("expected has_more true")
	}
	if page.Meta.Cursor == nil || *page.Meta.Cursor != "abc" {
		t.Error("expected cursor 'abc'")
	}
}

func TestOffsetPageUnmarshal(t *testing.T) {
	input := `{"data": [{"id": "s1"}], "total": 42}`

	type item struct {
		ID string `json:"id"`
	}

	var page OffsetPage[item]
	if err := json.Unmarshal([]byte(input), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 1 {
		t.Errorf("expected 1 item, got %d", len(page.Data))
	}
	if page.Total != 42 {
		t.Errorf("expected total 42, got %d", page.Total)
	}
}

func TestHelpers(t *testing.T) {
	s := String("hello")
	if *s != "hello" {
		t.Errorf("expected 'hello', got %q", *s)
	}

	b := Bool(true)
	if !*b {
		t.Error("expected true")
	}

	i := Int(42)
	if *i != 42 {
		t.Errorf("expected 42, got %d", *i)
	}
}
