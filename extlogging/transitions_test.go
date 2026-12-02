// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Steadybit GmbH

package extlogging

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	extension_kit "github.com/steadybit/extension-kit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type logLine struct {
	Level   string `json:"level"`
	Message string `json:"message"`
}

// captureLog sends the global logger to a buffer at debug level for the test, and returns a function reading the lines.
func captureLog(t *testing.T) func() []logLine {
	t.Helper()
	var buf bytes.Buffer
	previousLogger, previousLevel := log.Logger, zerolog.GlobalLevel()
	log.Logger = zerolog.New(&buf)
	zerolog.SetGlobalLevel(zerolog.DebugLevel)
	t.Cleanup(func() {
		log.Logger = previousLogger
		zerolog.SetGlobalLevel(previousLevel)
	})
	return func() []logLine {
		var lines []logLine
		for _, raw := range bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n")) {
			if len(raw) == 0 {
				continue
			}
			var l logLine
			require.NoError(t, json.Unmarshal(raw, &l))
			lines = append(lines, l)
		}
		buf.Reset()
		return lines
	}
}

func newTestTransitions(reminder time.Duration) (*Transitions, *time.Time) {
	now := time.Date(2026, 12, 1, 14, 0, 0, 0, time.UTC)
	tr := NewTransitions(reminder)
	tr.now = func() time.Time { return now }
	return tr, &now
}

func levels(lines []logLine) []string {
	var out []string
	for _, l := range lines {
		out = append(out, l.Level)
	}
	return out
}

func TestTransitions_warnsOnce_remindsWhileFailing_andReportsRecovery(t *testing.T) {
	read := captureLog(t)
	tr, now := newTestTransitions(15 * time.Minute)
	denied := errors.New("403 Forbidden")
	key := "discovery of EC2 instances in account 123"

	tr.Report(key, denied)
	first := read()
	assert.Equal(t, []string{"warn"}, levels(first))
	assert.Equal(t, key+" failed", first[0].Message)

	// Every interval for 14 minutes: debug only.
	for i := 0; i < 14; i++ {
		*now = now.Add(time.Minute)
		tr.Report(key, denied)
	}
	assert.Equal(t, []string{"debug"}, levels(read())[:1])

	// 15 minutes after the last warning: one reminder.
	*now = now.Add(time.Minute)
	tr.Report(key, denied)
	reminder := read()
	assert.Equal(t, []string{"warn"}, levels(reminder))
	assert.Equal(t, key+" still failing since 2026-12-01T14:00:00Z (16 attempts)", reminder[0].Message)

	*now = now.Add(5 * time.Minute)
	tr.Report(key, nil)
	recovered := read()
	assert.Equal(t, []string{"info"}, levels(recovered))
	assert.Equal(t, key+" recovered after 20m0s (16 failed attempts)", recovered[0].Message)

	// Success after success logs nothing; a new failure starts over with a warning.
	tr.Report(key, nil)
	assert.Empty(t, read())
	tr.Report(key, denied)
	assert.Equal(t, []string{"warn"}, levels(read()))
}

func TestTransitions_warnsAgainWhenTheErrorChanges(t *testing.T) {
	read := captureLog(t)
	tr, now := newTestTransitions(15 * time.Minute)

	tr.Report("poll", errors.New("403 Forbidden"))
	*now = now.Add(time.Minute)
	tr.Report("poll", errors.New("503 Service Unavailable"))

	lines := read()
	assert.Equal(t, []string{"warn", "warn"}, levels(lines))
	assert.Equal(t, "poll still failing, now with a different error", lines[1].Message)
}

func TestTransitions_keysAreIndependent(t *testing.T) {
	read := captureLog(t)
	tr, _ := newTestTransitions(15 * time.Minute)

	tr.Report("account 1", errors.New("403"))
	tr.Report("account 2", errors.New("403"))
	tr.Report("account 1", nil)

	assert.Equal(t, []string{"warn", "warn", "info"}, levels(read()))
}

func TestTransitions_observeReturnsTheOutcomeAndItsLevel_withoutLogging(t *testing.T) {
	read := captureLog(t)
	tr, now := newTestTransitions(10 * time.Minute)
	denied := errors.New("403")

	o := tr.Observe("poll", nil)
	assert.Equal(t, Succeeded, o.Kind)
	assert.Equal(t, zerolog.NoLevel, o.Level())

	o = tr.Observe("poll", denied)
	assert.Equal(t, Outcome{Kind: Failed, Since: *now, Attempts: 1}, o)
	assert.Equal(t, zerolog.WarnLevel, o.Level())

	*now = now.Add(time.Minute)
	assert.Equal(t, zerolog.DebugLevel, tr.Observe("poll", denied).Level())

	*now = now.Add(10 * time.Minute)
	o = tr.Observe("poll", denied)
	assert.Equal(t, StillFailing, o.Kind)
	assert.Equal(t, 3, o.Attempts)

	assert.Equal(t, FailedDifferently, tr.Observe("poll", errors.New("503")).Kind)

	o = tr.Observe("poll", nil)
	assert.Equal(t, Recovered, o.Kind)
	assert.Equal(t, 4, o.Attempts)
	assert.Equal(t, zerolog.InfoLevel, o.Level())

	assert.Empty(t, read())
}

func TestTransitions_requestIdsDoNotCountAsADifferentError(t *testing.T) {
	read := captureLog(t)
	tr, now := newTestTransitions(15 * time.Minute)
	aws := func(requestId string) error {
		return fmt.Errorf("operation error EC2: DescribeInstances, https response error StatusCode: 403, RequestID: %s, api error UnauthorizedOperation: not authorized", requestId)
	}

	tr.Report("ec2", aws("5f1c2a9e-0b7d-4c1e-9a55-1d2f3e4a5b6c"))
	*now = now.Add(time.Minute)
	tr.Report("ec2", aws("8d0e7f3a-1c2b-4d5e-8f9a-0b1c2d3e4f5a"))
	*now = now.Add(time.Minute)
	tr.Report("ec2", errors.New("operation error EC2: DescribeInstances, https response error StatusCode: 500, RequestID: abc, api error InternalError"))

	assert.Equal(t, []string{"warn", "debug", "warn"}, levels(read()))
}

func TestDefaultFingerprint(t *testing.T) {
	assert.Equal(t,
		DefaultFingerprint(extension_kit.ExtensionError{Title: "Access denied", Detail: new("RequestID: 1111aaaa, at 2026-12-01T14:02:03Z")}),
		DefaultFingerprint(fmt.Errorf("discover: %w", &extension_kit.ExtensionError{Title: "Access denied", Detail: new("RequestID: 2222bbbb, at 2026-12-01T14:05:06Z")})),
		"same title and detail apart from volatile parts, as a value or wrapped pointer")
	assert.NotEqual(t,
		DefaultFingerprint(extension_kit.ToError("Failed to discover EC2 instances", errors.New("AccessDenied"))),
		DefaultFingerprint(extension_kit.ToError("Failed to discover EC2 instances", errors.New("dial tcp: i/o timeout"))),
		"same title, different cause in the detail")
	assert.Equal(t,
		DefaultFingerprint(errors.New("GET /subscriptions failed: 403, X-Ms-Request-Id: 11111111-2222-3333-4444-555555555555 at 2026-12-01T14:02:03Z")),
		DefaultFingerprint(errors.New("GET /subscriptions failed: 403, X-Ms-Request-Id: 99999999-8888-7777-6666-555555555555 at 2026-12-01T14:03:04.5Z")))
	assert.Equal(t,
		DefaultFingerprint(errors.New(`Get "https://ec2.eu-west-1.amazonaws.com/": read tcp 10.0.0.5:54321->52.94.1.2:443: read: connection reset by peer`)),
		DefaultFingerprint(errors.New(`Get "https://ec2.eu-west-1.amazonaws.com/": read tcp 10.0.0.5:54399->52.94.1.2:443: read: connection reset by peer`)),
		"the ephemeral local port changes with every connection")
	assert.NotEqual(t,
		DefaultFingerprint(errors.New("dial tcp 52.94.1.2:443: i/o timeout")),
		DefaultFingerprint(errors.New("dial tcp 52.94.1.3:443: i/o timeout")),
		"a different remote address is a different error")
	assert.NotEqual(t, DefaultFingerprint(errors.New("status 403")), DefaultFingerprint(errors.New("status 500")))
}

func TestTransitions_typedNilExtensionErrorDoesNotPanic(t *testing.T) {
	read := captureLog(t)
	tr, _ := newTestTransitions(15 * time.Minute)
	var p *extension_kit.ExtensionError
	var err error = p

	assert.NotPanics(t, func() {
		tr.Report("poll", err)
		tr.Report("poll", err)
	})

	lines := read()
	assert.Equal(t, []string{"warn", "debug"}, levels(lines))
}

func TestTransitions_customFingerprint(t *testing.T) {
	read := captureLog(t)
	tr, _ := newTestTransitions(15 * time.Minute)
	tr.Fingerprint = func(error) string { return "always the same" }

	tr.Report("poll", errors.New("403"))
	tr.Report("poll", errors.New("500"))

	assert.Equal(t, []string{"warn", "debug"}, levels(read()))
}

func TestTransitions_zeroValueIsUsable(t *testing.T) {
	read := captureLog(t)
	var tr Transitions

	tr.Report("poll", errors.New("403"))
	tr.Report("poll", errors.New("403"))
	tr.Report("poll", nil)

	assert.Equal(t, []string{"warn", "debug", "info"}, levels(read()))
}

func TestTransitions_forgetDropsAFailingKeySilently(t *testing.T) {
	read := captureLog(t)
	tr, _ := newTestTransitions(15 * time.Minute)

	tr.Report("execution 42 poll", errors.New("403"))
	tr.Forget("execution 42 poll")
	tr.Report("execution 42 poll", nil)

	assert.Equal(t, []string{"warn"}, levels(read()), "no recovery line after Forget")
	assert.Empty(t, tr.failing)
}

func TestTransitions_noReminderWhenDisabled(t *testing.T) {
	read := captureLog(t)
	tr, now := newTestTransitions(0)

	tr.Report("poll", errors.New("403"))
	*now = now.Add(24 * time.Hour)
	tr.Report("poll", errors.New("403"))

	assert.Equal(t, []string{"warn", "debug"}, levels(read()))
}
