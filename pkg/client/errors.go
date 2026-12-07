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
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/a2aproject/a2a-go/v2/a2a"
)

// ResponseParams returns the metadata of the response that carried err: HTTP
// headers, or gRPC header and trailer metadata, with lowercase keys. It returns
// nil when err does not wrap an *a2a.Error received from a peer. The result is
// a copy.
func ResponseParams(err error) map[string][]string {
	var a2aErr *a2a.Error
	if !errors.As(err, &a2aErr) || len(a2aErr.ServiceParams) == 0 {
		return nil
	}
	out := make(map[string][]string, len(a2aErr.ServiceParams))
	for k, v := range a2aErr.ServiceParams {
		out[k] = slices.Clone(v)
	}
	return out
}

// RetryAfter returns how long the peer asked the caller to wait before retrying,
// read from the Retry-After header of the response that carried err. It reports
// false when err carries no usable Retry-After. A date in the past yields zero.
func RetryAfter(err error) (time.Duration, bool) {
	return retryAfterAt(err, time.Now())
}

func retryAfterAt(err error, now time.Time) (time.Duration, bool) {
	values := ResponseParams(err)["retry-after"]
	if len(values) == 0 {
		return 0, false
	}
	v := strings.TrimSpace(values[0])
	if secs, convErr := strconv.Atoi(v); convErr == nil {
		if secs < 0 {
			return 0, false
		}
		return time.Duration(secs) * time.Second, true
	}
	if t, parseErr := http.ParseTime(v); parseErr == nil {
		return max(t.Sub(now), 0), true
	}
	return 0, false
}
