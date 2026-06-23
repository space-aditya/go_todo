package store

import (
	"testing"

	"github.com/space-aditya/go_todo/internal/model"
)

func TestParseDueDate(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		want    string
		wantErr error
	}{
		{name: "date format", value: "2026-06-23", want: "2026-06-23", wantErr: nil},
		{name: "rfc3339 format", value: "2026-06-23T15:04:05Z", want: "2026-06-23", wantErr: nil},
		{name: "empty", value: "", want: "", wantErr: model.ErrInvalidDueDate},
		{name: "invalid", value: "not-a-date", want: "", wantErr: model.ErrInvalidDueDate},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseDueDate(tc.value)
			if tc.wantErr != nil {
				if err != tc.wantErr {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if got.Format("2006-01-02") != tc.want {
				t.Fatalf("expected %q, got %q", tc.want, got.Format("2006-01-02"))
			}
		})
	}
}
