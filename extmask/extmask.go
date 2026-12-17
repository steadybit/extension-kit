// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Steadybit GmbH

// Package extmask hides user-supplied values that may be secrets in what an extension logs or returns as
// messages: the values of command-line arguments such as "--env KEY=VALUE" (Args), known values in a tool's
// output (Masker, also used by extcmd.CmdState.MaskValues) and credential headers (MaskHeaders).
//
// The agent masks keywords such as "password=", "token=" or an Authorization header in the messages it forwards
// to the platform. A value without such a keyword, e.g. the value of an environment variable a load test prints,
// is only known to the extension, which is what this package is for.
package extmask

import (
	"net/http"
	"slices"
	"strings"
	"sync"
)

// Mask replaces a hidden value.
const Mask = "***"

// MinLength is the shortest value a Masker hides. Shorter values ("1", "true", "eu") would also hide unrelated
// parts of the output, and are no real secret.
const MinLength = 4

// Args names the command-line arguments that carry user values in the form "key=value", which may be secrets.
// The zero value matches nothing.
type Args struct {
	// Flags followed by a "key=value" argument, e.g. "--env" for "--env KEY=VALUE".
	Flags []string
	// Prefixes of a "key=value" argument, e.g. "-D" for "-Dkey=value". The key must not be empty.
	Prefixes []string
	// Keep lists keys (without flag or prefix) whose values stay readable, e.g. properties the extension sets itself.
	Keep []string
}

// Mask returns a copy of the command with the values of the matching arguments replaced by Mask, e.g. for logging.
// The command itself is unchanged.
func (a Args) Mask(command []string) []string {
	masked := slices.Clone(command)
	for _, i := range a.indexes(command) {
		key, _, _ := strings.Cut(command[i], "=")
		masked[i] = key + "=" + Mask
	}
	return masked
}

// Join returns the command joined with spaces, with the values of the matching arguments replaced by Mask.
func (a Args) Join(command []string) string {
	return strings.Join(a.Mask(command), " ")
}

// Values returns the values of the matching arguments, e.g. to hide them in the command's output with a Masker.
func (a Args) Values(command []string) []string {
	var values []string
	for _, i := range a.indexes(command) {
		_, value, _ := strings.Cut(command[i], "=")
		values = append(values, value)
	}
	return values
}

// indexes returns the positions of the "key=value" arguments whose value is to be hidden.
func (a Args) indexes(command []string) []int {
	var result []int
	for i, arg := range command {
		key, _, found := strings.Cut(arg, "=")
		if !found {
			continue
		}
		name := ""
		if i > 0 && slices.Contains(a.Flags, command[i-1]) {
			name = key
		} else {
			for _, prefix := range a.Prefixes {
				if len(key) > len(prefix) && strings.HasPrefix(key, prefix) {
					name = strings.TrimPrefix(key, prefix)
					break
				}
			}
		}
		if name != "" && !slices.Contains(a.Keep, name) {
			result = append(result, i)
		}
	}
	return result
}

// Masker replaces known secret values in text by Mask. It is safe for concurrent use; the zero value hides nothing
// until values are added.
type Masker struct {
	mu     sync.RWMutex
	values []string // longest first, so a value containing another one is hidden as a whole
}

// NewMasker returns a Masker hiding the given values.
func NewMasker(values ...string) *Masker {
	m := &Masker{}
	m.Add(values...)
	return m
}

// Add adds values to hide. Values shorter than MinLength and duplicates are ignored.
func (m *Masker) Add(values ...string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, value := range values {
		if len(value) >= MinLength && !slices.Contains(m.values, value) {
			m.values = append(m.values, value)
		}
	}
	slices.SortStableFunc(m.values, func(a, b string) int { return len(b) - len(a) })
}

// Mask returns s with every known value replaced by Mask. A nil Masker returns s unchanged.
func (m *Masker) Mask(s string) string {
	if m == nil {
		return s
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, value := range m.values {
		s = strings.ReplaceAll(s, value, Mask)
	}
	return s
}

// IsSecretHeader reports whether a header carries credentials: Authorization, Proxy-Authorization, Cookie,
// Set-Cookie, or a name containing "key", "token" or "secret" (e.g. X-Api-Key, X-Auth-Token), case-insensitive.
func IsSecretHeader(name string) bool {
	lower := strings.ToLower(name)
	switch lower {
	case "authorization", "proxy-authorization", "cookie", "set-cookie":
		return true
	}
	return strings.Contains(lower, "key") || strings.Contains(lower, "token") || strings.Contains(lower, "secret")
}

// MaskHeaders returns a copy of the headers, e.g. for logging, with the values of the headers IsSecretHeader
// reports replaced by Mask.
func MaskHeaders(headers http.Header) http.Header {
	redacted := make(http.Header, len(headers))
	for name, values := range headers {
		if IsSecretHeader(name) {
			redacted[name] = []string{Mask}
		} else {
			redacted[name] = values
		}
	}
	return redacted
}
