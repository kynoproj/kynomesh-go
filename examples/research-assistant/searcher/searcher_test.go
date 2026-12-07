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

package searcher

import (
	"context"
	"testing"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2asrv"
)

func execute(t *testing.T, modes []string) *a2a.Message {
	t.Helper()
	ec := &a2asrv.ExecutorContext{
		Message:             a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart("tell me about a2a")),
		AcceptedOutputModes: modes,
	}
	for ev, err := range (&Executor{}).Execute(context.Background(), ec) {
		if err != nil {
			t.Fatalf("Execute: %v", err)
		}
		msg, ok := ev.(*a2a.Message)
		if !ok {
			t.Fatalf("event = %T, want *a2a.Message", ev)
		}
		return msg
	}
	t.Fatal("Execute yielded no events")
	return nil
}

func TestExecuteOutputModes(t *testing.T) {
	tests := []struct {
		name     string
		modes    []string
		wantData bool
	}{
		{"no preference", nil, false},
		{"text only", []string{"text/plain"}, false},
		{"json only", []string{"application/json"}, true},
		{"json with parameters", []string{"Application/JSON; charset=utf-8"}, true},
		{"both, text preferred", []string{"text/plain", "application/json"}, false},
		{"unrelated modes", []string{"image/png"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := execute(t, tt.modes)
			if len(msg.Parts) != 1 {
				t.Fatalf("parts = %d, want 1", len(msg.Parts))
			}
			p := msg.Parts[0]
			if gotData := p.Data() != nil; gotData != tt.wantData {
				t.Fatalf("data part = %v, want %v (text %q)", gotData, tt.wantData, p.Text())
			}
			if !tt.wantData && p.Text() == "" {
				t.Error("text reply is empty")
			}
		})
	}
}
