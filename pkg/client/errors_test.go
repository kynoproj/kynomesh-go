/*
Copyright 2026 The Kynoproj Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package client

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/a2aproject/a2a-go/v2/a2a"
)

func TestResponseParams(t *testing.T) {
	params := map[string][]string{"retry-after": {"3"}}
	wrapped := fmt.Errorf("call peer: %w", &a2a.Error{Err: a2a.ErrServerError, ServiceParams: params})

	tests := []struct {
		name string
		err  error
		want map[string][]string
	}{
		{"a2a error", &a2a.Error{Err: a2a.ErrServerError, ServiceParams: params}, params},
		{"wrapped", wrapped, params},
		{"no params", &a2a.Error{Err: a2a.ErrServerError}, nil},
		{"plain error", errors.New("boom"), nil},
		{"nil", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ResponseParams(tt.err)
			if len(got) != len(tt.want) {
				t.Fatalf("ResponseParams() = %v, want %v", got, tt.want)
			}
			for k, v := range tt.want {
				if fmt.Sprint(got[k]) != fmt.Sprint(v) {
					t.Errorf("ResponseParams()[%q] = %v, want %v", k, got[k], v)
				}
			}
		})
	}
}

func TestResponseParamsReturnsCopy(t *testing.T) {
	err := &a2a.Error{Err: a2a.ErrServerError, ServiceParams: map[string][]string{"x-trace-id": {"abc"}}}
	got := ResponseParams(err)
	got["x-trace-id"][0] = "changed"
	delete(got, "x-trace-id")
	if v := err.ServiceParams["x-trace-id"]; len(v) != 1 || v[0] != "abc" {
		t.Errorf("ResponseParams exposed the error's own map: %v", err.ServiceParams)
	}
}

func TestRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	withHeader := func(v ...string) error {
		return &a2a.Error{Err: a2a.ErrServerError, ServiceParams: map[string][]string{"retry-after": v}}
	}
	tests := []struct {
		name   string
		err    error
		want   time.Duration
		wantOK bool
	}{
		{"seconds", withHeader("7"), 7 * time.Second, true},
		{"zero seconds", withHeader("0"), 0, true},
		{"http date", withHeader(now.Add(90 * time.Second).Format("Mon, 02 Jan 2006 15:04:05 GMT")), 90 * time.Second, true},
		{"date in the past", withHeader(now.Add(-time.Minute).Format("Mon, 02 Jan 2006 15:04:05 GMT")), 0, true},
		{"negative seconds", withHeader("-5"), 0, false},
		{"garbage", withHeader("soon"), 0, false},
		{"empty values", withHeader(), 0, false},
		{"absent", &a2a.Error{Err: a2a.ErrServerError}, 0, false},
		{"plain error", errors.New("boom"), 0, false},
		{"nil", nil, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := retryAfterAt(tt.err, now)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("retryAfterAt() = (%v, %v), want (%v, %v)", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
