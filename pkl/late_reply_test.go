//===----------------------------------------------------------------------===//
// Copyright © 2024-2025 Apple Inc. and the Pkl project authors. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//   https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//===----------------------------------------------------------------------===//

package pkl

import (
	"bytes"
	"log"
	"sync"
	"testing"

	"github.com/apple/pkl-go/pkl/internal"
	"github.com/apple/pkl-go/pkl/internal/msgapi"
)

// captureDefaultLog redirects the default logger's output for the duration of
// the test and returns the buffer it is captured in.
func captureDefaultLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(prev) })
	return &buf
}

// An evaluate response whose request id is not pending must be ignored
// without writing to the default logger.
func TestHandleEvaluateResponseUnknownRequestIdIsSilent(t *testing.T) {
	buf := captureDefaultLog(t)

	e := &evaluator{pendingRequests: &sync.Map{}}
	e.handleEvaluateResponse(&msgapi.EvaluateResponse{RequestId: 42})

	if buf.Len() != 0 {
		t.Fatalf("expected no log output, got: %q", buf.String())
	}
}

type stubManagerImpl struct {
	in     chan msgapi.IncomingMessage
	out    chan msgapi.OutgoingMessage
	closed chan error
}

func (s *stubManagerImpl) init() error                          { return nil }
func (s *stubManagerImpl) deinit() error                        { return nil }
func (s *stubManagerImpl) inChan() chan msgapi.IncomingMessage  { return s.in }
func (s *stubManagerImpl) outChan() chan msgapi.OutgoingMessage { return s.out }
func (s *stubManagerImpl) closedChan() chan error               { return s.closed }
func (s *stubManagerImpl) getVersion() (*internal.Semver, error) {
	return nil, nil
}

// A create-evaluator response whose request id is not pending must be ignored
// without writing to the default logger.
func TestListenUnknownCreateEvaluatorRequestIdIsSilent(t *testing.T) {
	buf := captureDefaultLog(t)

	impl := &stubManagerImpl{
		in:     make(chan msgapi.IncomingMessage, 1),
		out:    make(chan msgapi.OutgoingMessage, 1),
		closed: make(chan error, 1),
	}
	impl.in <- &msgapi.CreateEvaluatorResponse{RequestId: 42}

	m := &evaluatorManager{
		impl:              impl,
		interrupts:        &sync.Map{},
		evaluators:        &sync.Map{},
		pendingEvaluators: &sync.Map{},
	}
	m.listen()

	if buf.Len() != 0 {
		t.Fatalf("expected no log output, got: %q", buf.String())
	}
}
