// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Steadybit GmbH

package extlogging

import (
	"sync"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// DefaultReminder is how often Transitions repeats the warning for an operation that keeps failing with the same error.
const DefaultReminder = 15 * time.Minute

// Transitions tracks the outcome of recurring operations, such as a discovery or a poll loop, by key, so a failure that
// repeats on every interval neither floods the log nor gets lost in it:
//
//   - the first failure, and a failure with a different error, at WARN;
//   - while it keeps failing with the same error, one reminder at WARN every Reminder, saying since when and how often;
//   - all other repeated failures at DEBUG;
//   - the first success after a failure at INFO, saying how long it failed.
//
// Successes that follow successes are not logged. Report logs a standard line; callers that log their own, richer line
// use Observe and log at the Level it returns. Both are safe for concurrent use.
type Transitions struct {
	// Reminder is the interval of the repeated warning while an operation keeps failing; zero or less turns it off.
	Reminder time.Duration

	now     func() time.Time
	mu      sync.Mutex
	failing map[string]*failure
}

type failure struct {
	since      time.Time
	lastLogged time.Time
	attempts   int
	message    string
}

// OutcomeKind says what one outcome means for a recurring operation.
type OutcomeKind int

const (
	// Succeeded follows a success: nothing to log.
	Succeeded OutcomeKind = iota
	// Recovered is the first success after one or more failures.
	Recovered
	// Failed is the first failure after a success, or the very first outcome.
	Failed
	// FailedDifferently is a failure with a different error than the previous one.
	FailedDifferently
	// StillFailing is a failure with the same error, and the reminder is due.
	StillFailing
	// FailedAgain is a failure with the same error, and the reminder is not due.
	FailedAgain
)

// Outcome is what Observe decided about one outcome. Since and Attempts describe the failure streak: for Recovered the
// one that just ended, for the failure kinds the current one including this attempt.
type Outcome struct {
	Kind     OutcomeKind
	Since    time.Time
	Attempts int
}

// Level is the level to log the outcome at; zerolog.NoLevel means not at all.
func (o Outcome) Level() zerolog.Level {
	switch o.Kind {
	case Recovered:
		return zerolog.InfoLevel
	case Failed, FailedDifferently, StillFailing:
		return zerolog.WarnLevel
	case FailedAgain:
		return zerolog.DebugLevel
	default:
		return zerolog.NoLevel
	}
}

// NewTransitions returns Transitions that repeat the warning for a lasting failure every reminder.
func NewTransitions(reminder time.Duration) *Transitions {
	return &Transitions{Reminder: reminder, now: time.Now, failing: map[string]*failure{}}
}

var defaultTransitions = NewTransitions(DefaultReminder)

// ReportTransition reports the outcome of a recurring operation to a shared Transitions with the DefaultReminder.
// The key names the operation and what it ran against, e.g. "discovery of AWS EC2 instances in account 123, eu-west-1",
// because it is the subject of every log line.
func ReportTransition(key string, err error) {
	defaultTransitions.Report(key, err)
}

// Observe records one outcome of the operation named by key, err being nil on success, and returns what it means.
func (t *Transitions) Observe(key string, err error) Outcome {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.now()
	f := t.failing[key]

	if err == nil {
		if f == nil {
			return Outcome{Kind: Succeeded}
		}
		delete(t.failing, key)
		return Outcome{Kind: Recovered, Since: f.since, Attempts: f.attempts}
	}

	message := err.Error()
	if f == nil {
		t.failing[key] = &failure{since: now, lastLogged: now, attempts: 1, message: message}
		return Outcome{Kind: Failed, Since: now, Attempts: 1}
	}

	f.attempts++
	kind := FailedAgain
	switch {
	case message != f.message:
		kind = FailedDifferently
		f.message = message
		f.lastLogged = now
	case t.Reminder > 0 && now.Sub(f.lastLogged) >= t.Reminder:
		kind = StillFailing
		f.lastLogged = now
	}
	return Outcome{Kind: kind, Since: f.since, Attempts: f.attempts}
}

// Report records one outcome of the operation named by key, err being nil on success, and logs it.
func (t *Transitions) Report(key string, err error) {
	o := t.Observe(key, err)
	if o.Kind == Succeeded {
		return
	}
	failingFor := t.now().Sub(o.Since).Round(time.Second)
	event := log.WithLevel(o.Level()).Str("key", key).Int("attempts", o.Attempts)
	switch o.Kind {
	case Recovered:
		event.Str("failingFor", failingFor.String()).Msgf("%s recovered after %s (%d failed attempts)", key, failingFor, o.Attempts)
	case Failed:
		event.Err(err).Msgf("%s failed", key)
	case FailedDifferently:
		event.Time("failingSince", o.Since).Err(err).Msgf("%s still failing, now with a different error", key)
	case StillFailing:
		event.Time("failingSince", o.Since).Err(err).Msgf("%s still failing since %s (%d attempts)", key, o.Since.Format(time.RFC3339), o.Attempts)
	default:
		event.Err(err).Msgf("%s failed again", key)
	}
}
