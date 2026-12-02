// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Steadybit GmbH

package extlogging

import (
	"errors"
	"regexp"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	extension_kit "github.com/steadybit/extension-kit"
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
// Whether two errors are "the same" is decided by Fingerprint, see DefaultFingerprint. Successes that follow successes
// are not logged. Report logs a standard line; callers that log their own, richer line use Observe and log at the Level
// it returns. Both are safe for concurrent use.
//
// Keys should come from a bounded set (a discovery, an account and region), because a key that stops reporting while it
// fails stays tracked; call Forget when such an operation ends. The zero value is usable, without reminders; prefer
// NewTransitions.
type Transitions struct {
	// Reminder is the interval of the repeated warning while an operation keeps failing; zero or less turns it off.
	Reminder time.Duration
	// Fingerprint reduces an error to what makes it "the same" error; nil means DefaultFingerprint.
	Fingerprint func(error) string

	now     func() time.Time
	mu      sync.Mutex
	failing map[string]*failure
}

type failure struct {
	since       time.Time
	lastLogged  time.Time
	attempts    int
	fingerprint string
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
// because it is the subject of every log line. Keys should come from a bounded set, see Transitions.
func ReportTransition(key string, err error) {
	defaultTransitions.Report(key, err)
}

// ForgetTransition stops tracking key in the shared Transitions, see Transitions.Forget.
func ForgetTransition(key string) {
	defaultTransitions.Forget(key)
}

var volatileParts = regexp.MustCompile(
	`(?i)(request[-_ ]?id|x-ms-request-id|correlation[-_ ]?id|trace[-_ ]?id)["'=:\s]+[^\s,;)"']+` + // AWS, Azure, GCP request ids
		`|[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}` + // UUIDs
		`|\b[0-9a-f]{16,}\b` + // long hex ids
		`|:\d{1,5}->` + // the ephemeral local port of a connection: "read tcp 10.0.0.5:54321->52.94.1.2:443"
		`|\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:?\d{2})?`) // timestamps

// DefaultFingerprint decides whether two errors are the same: by the title and detail of an ExtensionError in the chain,
// else by the error text, in both cases with request ids, UUIDs, long hex ids, timestamps and the local port of a connection masked. Cloud SDK errors
// carry a request id that differs on every call; compared verbatim, every attempt would count as a different error and
// warn. The detail counts because extensions usually keep the title fixed ("Failed to discover EC2 instances") and put
// the cause, which may change, into the detail.
func DefaultFingerprint(err error) string {
	if extErr, found := extensionErrorIn(err); found {
		if extErr == nil {
			return errNilExtensionError.Error()
		}
		detail := ""
		if extErr.Detail != nil {
			detail = *extErr.Detail
		}
		return volatileParts.ReplaceAllString(extErr.Title+"\x00"+detail, "…")
	}
	return volatileParts.ReplaceAllString(err.Error(), "…")
}

var errNilExtensionError = errors.New("nil *ExtensionError")

// extensionErrorIn returns the ExtensionError in err's chain; found with a nil result is a typed nil *ExtensionError,
// whose Error() panics.
func extensionErrorIn(err error) (*extension_kit.ExtensionError, bool) {
	var ptr *extension_kit.ExtensionError
	if errors.As(err, &ptr) {
		return ptr, true
	}
	var val extension_kit.ExtensionError
	if errors.As(err, &val) {
		return &val, true
	}
	return nil, false
}

// loggable replaces a typed nil *ExtensionError, which would panic when logged, with a plain error saying what it was.
func loggable(err error) error {
	if extErr, found := extensionErrorIn(err); found && extErr == nil {
		return errNilExtensionError
	}
	return err
}

func (t *Transitions) clock() time.Time {
	if t.now != nil {
		return t.now()
	}
	return time.Now()
}

// Observe records one outcome of the operation named by key, err being nil on success, and returns what it means.
func (t *Transitions) Observe(key string, err error) Outcome {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.failing == nil {
		t.failing = map[string]*failure{}
	}
	now := t.clock()
	f := t.failing[key]

	if err == nil {
		if f == nil {
			return Outcome{Kind: Succeeded}
		}
		delete(t.failing, key)
		return Outcome{Kind: Recovered, Since: f.since, Attempts: f.attempts}
	}

	fingerprint := t.fingerprint(err)
	if f == nil {
		t.failing[key] = &failure{since: now, lastLogged: now, attempts: 1, fingerprint: fingerprint}
		return Outcome{Kind: Failed, Since: now, Attempts: 1}
	}

	f.attempts++
	kind := FailedAgain
	switch {
	case fingerprint != f.fingerprint:
		kind = FailedDifferently
		f.fingerprint = fingerprint
		f.lastLogged = now
	case t.Reminder > 0 && now.Sub(f.lastLogged) >= t.Reminder:
		kind = StillFailing
		f.lastLogged = now
	}
	return Outcome{Kind: kind, Since: f.since, Attempts: f.attempts}
}

func (t *Transitions) fingerprint(err error) string {
	if t.Fingerprint != nil {
		return t.Fingerprint(err)
	}
	return DefaultFingerprint(err)
}

// Forget stops tracking key, for an operation that ended (a poll loop of a finished execution, a removed account) and
// might otherwise stay tracked as failing for the life of the process. Nothing is logged.
func (t *Transitions) Forget(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.failing, key)
}

// Report records one outcome of the operation named by key, err being nil on success, and logs it.
func (t *Transitions) Report(key string, err error) {
	o := t.Observe(key, err)
	if o.Kind == Succeeded {
		return
	}
	failingFor := t.clock().Sub(o.Since).Round(time.Second)
	err = loggable(err)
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
