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

package server

import (
	"context"
	"iter"
	"testing"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2asrv"
)

// replyExecutor answers with one message carrying the given IDs.
type replyExecutor struct {
	contextID string
	taskID    a2a.TaskID
}

func (e replyExecutor) Execute(_ context.Context, _ *a2asrv.ExecutorContext) iter.Seq2[a2a.Event, error] {
	return func(yield func(a2a.Event, error) bool) {
		msg := a2a.NewMessage(a2a.MessageRoleAgent, a2a.NewTextPart("ok"))
		msg.ContextID = e.contextID
		msg.TaskID = e.taskID
		yield(msg, nil)
	}
}

func (replyExecutor) Cancel(_ context.Context, _ *a2asrv.ExecutorContext) iter.Seq2[a2a.Event, error] {
	return func(yield func(a2a.Event, error) bool) {}
}

// TestMessageReplyContextID pins a2a-go 2.9.0: a message reply gets the
// execution's contextId unless the agent set one, and its taskId is cleared.
func TestMessageReplyContextID(t *testing.T) {
	tests := []struct {
		name          string
		reqContextID  string
		exec          replyExecutor
		wantContextID string // empty means any non-empty value
	}{
		{"request context ID", "ctx-1", replyExecutor{}, "ctx-1"},
		{"generated context ID", "", replyExecutor{}, ""},
		{"agent context ID kept", "ctx-1", replyExecutor{contextID: "agent-ctx"}, "agent-ctx"},
		{"agent task ID cleared", "ctx-1", replyExecutor{taskID: "task-x"}, "ctx-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := a2asrv.NewHandler(tt.exec)
			req := &a2a.SendMessageRequest{Message: a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart("hi"))}
			req.Message.ContextID = tt.reqContextID

			res, err := h.SendMessage(context.Background(), req)
			if err != nil {
				t.Fatalf("SendMessage: %v", err)
			}
			reply, ok := res.(*a2a.Message)
			if !ok {
				t.Fatalf("result = %T, want *a2a.Message", res)
			}
			switch {
			case tt.wantContextID != "" && reply.ContextID != tt.wantContextID:
				t.Errorf("ContextID = %q, want %q", reply.ContextID, tt.wantContextID)
			case tt.wantContextID == "" && reply.ContextID == "":
				t.Error("ContextID is empty, want the execution's")
			}
			if reply.TaskID != "" {
				t.Errorf("TaskID = %q, want empty", reply.TaskID)
			}
		})
	}
}
