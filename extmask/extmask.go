// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Steadybit GmbH

// Package extmask hides user-supplied values that may be secrets in what an extension logs or returns as
// messages: the values of command-line arguments such as "--env KEY=VALUE" (Args), known values in a tool's
// output (Masker, also used by extcmd.CmdState.MaskValues) and credential headers (MaskHeaders).
//
// The agent masks keywords such as "password=", "token=" or an Authorization header in the messages it forwards
// to the platform. A value without such a keyword, e.g. the value of an environment variable a load test prints,
// is only known to the extension, which is what this package is for.
//
// Values are matched as written. A tool that prints a value encoded (URL-encoded, JSON-escaped, base64, e.g. in a
// Basic Authorization header) is not caught; the agent's keyword masking covers the common headers.
package extmask

import (
	"net/http"
	"net/url"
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
	// Prefixes of a "key=value" argument, e.g. "-D" for "-Dkey=value", or "--env=" for "--env=KEY=VALUE".
	// The key must not be empty, unless the prefix ends in "=". After a flag, an empty key is masked too.
	Prefixes []string
	// Keep lists keys (without flag or prefix) whose values stay readable, e.g. properties the extension sets itself.
	Keep []string
}

// Mask returns a copy of the command with the values of the matching arguments replaced by Mask, e.g. for logging.
// The command itself is unchanged.
func (a Args) Mask(command []string) []string {
	masked := slices.Clone(command)
	for i := range command {
		if head, _, _, ok := a.split(command, i); ok {
			masked[i] = head + Mask
		}
	}
	return masked
}

// Join returns the command joined with spaces, with the values of the matching arguments replaced by Mask.
func (a Args) Join(command []string) string {
	return strings.Join(a.Mask(command), " ")
}

// Values returns the values of the matching arguments, e.g. to hide them in the command's output with a Masker.
// Most of them are usually no secrets; see SecretValues for hiding them in output that is read or parsed.
func (a Args) Values(command []string) []string {
	var values []string
	for i := range command {
		if _, _, value, ok := a.split(command, i); ok {
			values = append(values, value)
		}
	}
	return values
}

// SecretValues returns the values of the matching arguments whose key looks like it names a secret (IsSecretName),
// and the password of any value that is a URL with one ("postgres://user:pw@host"), e.g. to hide them in the
// command's output with a Masker. Hiding every value there would also hide plain settings
// such as "users=1000" or "protocol=https" in the output, garbling it and what is parsed from it. A secret under a
// neutral key is not returned; Mask and Join still hide it in the command.
func (a Args) SecretValues(command []string) []string {
	var values []string
	for i := range command {
		_, key, value, ok := a.split(command, i)
		if !ok {
			continue
		}
		if IsSecretName(key) {
			values = append(values, value)
		} else {
			values = append(values, urlPasswords(value)...)
		}
	}
	return values
}

// split splits command[i] into everything up to and including the "=" before the value, and the value, if it is a
// "key=value" argument whose value is to be hidden.
func (a Args) split(command []string, i int) (head, key, value string, ok bool) {
	arg := command[i]
	rest := ""
	// After a flag ("--env =VALUE") or a prefix ending in "=" ("--env==VALUE") the argument is a user value even
	// without a key; after a prefix like "-D" an empty key ("-D=x") is not one of the arguments meant.
	emptyKey := false
	if i > 0 && slices.Contains(a.Flags, command[i-1]) {
		rest = arg
		emptyKey = true
	} else {
		for _, prefix := range a.Prefixes {
			if strings.HasPrefix(arg, prefix) {
				rest = arg[len(prefix):]
				emptyKey = strings.HasSuffix(prefix, "=")
				break
			}
		}
	}
	key, value, found := strings.Cut(rest, "=")
	if !found || (key == "" && !emptyKey) || (key != "" && slices.Contains(a.Keep, key)) {
		return "", "", "", false
	}
	return arg[:len(arg)-len(value)], key, value, true
}

// Masker replaces known secret values in text by Mask. It is safe for concurrent use; the zero value hides nothing
// until values are added.
type Masker struct {
	mu     sync.RWMutex
	values []string
}

// NewMasker returns a Masker hiding the given values.
func NewMasker(values ...string) *Masker {
	m := &Masker{}
	m.Add(values...)
	return m
}

// Add adds values to hide. Each line of a multi-line value (e.g. a PEM key) is hidden on its own too, as output is
// often masked line by line. Values and lines shorter than MinLength, and duplicates, are ignored.
func (m *Masker) Add(values ...string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, value := range values {
		m.add(value)
		if strings.Contains(value, "\n") {
			for _, line := range strings.Split(value, "\n") {
				m.add(strings.TrimSuffix(line, "\r"))
			}
		}
	}
}

func (m *Masker) add(value string) {
	if len(value) >= MinLength && !slices.Contains(m.values, value) {
		m.values = append(m.values, value)
	}
}

// Mask returns s with every known value replaced by Mask. Overlapping or adjacent values become one Mask. A nil
// Masker returns s unchanged.
func (m *Masker) Mask(s string) string {
	return m.mask(s, false)
}

// MaskPartial is Mask for text that may end partway through a value, e.g. a line whose rest has not been written
// yet: a trailing part that is the start of a known value is replaced by Mask too, down to a single character. Use it
// only for text that may still continue, as it also hides the end of complete text that happens to match.
func (m *Masker) MaskPartial(s string) string {
	return m.mask(s, true)
}

func (m *Masker) mask(s string, partial bool) string {
	if m == nil {
		return s
	}
	m.mu.RLock()
	defer m.mu.RUnlock()

	var hidden []bool // per byte of s
	hide := func(from, to int) {
		if hidden == nil {
			hidden = make([]bool, len(s))
		}
		for i := from; i < to; i++ {
			hidden[i] = true
		}
	}
	for _, value := range m.values {
		for start := 0; start < len(s); {
			i := strings.Index(s[start:], value)
			if i < 0 {
				break
			}
			hide(start+i, start+i+len(value))
			start += i + 1
		}
		if partial {
			for n := min(len(value)-1, len(s)); n > 0; n-- {
				if strings.HasSuffix(s, value[:n]) {
					hide(len(s)-n, len(s))
					break
				}
			}
		}
	}
	if hidden == nil {
		return s
	}

	var b strings.Builder
	for i := 0; i < len(s); {
		if !hidden[i] {
			b.WriteByte(s[i])
			i++
			continue
		}
		b.WriteString(Mask)
		for i < len(s) && hidden[i] {
			i++
		}
	}
	return b.String()
}

// urlPasswords returns the password of a URL value ("postgres://user:pw@host") as written and, if it is
// percent-encoded ("p%40ss"), also decoded: a tool may print either.
func urlPasswords(value string) []string {
	u, err := url.Parse(value)
	if err != nil || u.User == nil {
		return nil
	}
	password, set := u.User.Password()
	if !set {
		return nil
	}
	passwords := []string{password}
	_, authority, _ := strings.Cut(value, "//")
	if end := strings.IndexAny(authority, "/?#"); end >= 0 {
		authority = authority[:end]
	}
	if at := strings.LastIndex(authority, "@"); at >= 0 {
		if _, raw, _ := strings.Cut(authority[:at], ":"); raw != password {
			passwords = append(passwords, raw)
		}
	}
	return passwords
}

// secretNameParts are the parts of a name that mark its value as a secret, e.g. "API_KEY", "token", "DB_PASS",
// "client_secret", "pwd", "credentials", "basicAuth", "COOKIE", "SESSION_ID", "BEARER", "JWT" or "DSN".
var secretNameParts = []string{"key", "token", "secret", "pass", "pwd", "credential", "auth", "cookie", "session", "bearer", "jwt", "dsn"}

// IsSecretName reports whether a variable or property name looks like it holds a secret: it contains, ignoring case,
// "key", "token", "secret", "pass" (password, passwd), "pwd", "credential", "auth", "cookie", "session", "bearer",
// "jwt" or "dsn".
func IsSecretName(name string) bool {
	lower := strings.ToLower(name)
	for _, part := range secretNameParts {
		if strings.Contains(lower, part) {
			return true
		}
	}
	return false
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
