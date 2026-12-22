// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Steadybit GmbH

package extmask

import (
	"net/http"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestArgs(t *testing.T) {
	tests := []struct {
		name       string
		args       Args
		command    []string
		wantJoined string
		wantValues []string
	}{
		{
			name:       "values after a flag (k6, postman)",
			args:       Args{Flags: []string{"--env", "-e", "--env-var"}},
			command:    []string{"k6", "run", "--env", "TOKEN=abc123", "-e", "USER=bob", "--env-var", "url=https://x", "script.js"},
			wantJoined: "k6 run --env TOKEN=*** -e USER=*** --env-var url=*** script.js",
			wantValues: []string{"abc123", "bob", "https://x"},
		},
		{
			name:       "a value containing '=' is hidden as a whole",
			args:       Args{Flags: []string{"--env"}},
			command:    []string{"k6", "--env", "QUERY=a=b&c=d"},
			wantJoined: "k6 --env QUERY=***",
			wantValues: []string{"a=b&c=d"},
		},
		{
			name:       "prefixed values (jmeter, gatling)",
			args:       Args{Prefixes: []string{"-J", "-D"}},
			command:    []string{"jmeter", "-n", "-Jpassword=secret1", "-Dfoo=bar", "-t", "plan.jmx"},
			wantJoined: "jmeter -n -Jpassword=*** -Dfoo=*** -t plan.jmx",
			wantValues: []string{"secret1", "bar"},
		},
		{
			name:       "a prefix without key and an argument without '=' stay",
			args:       Args{Flags: []string{"--env"}, Prefixes: []string{"-D"}},
			command:    []string{"tool", "-D=x", "--env", "NOVALUE", "--other", "a=b"},
			wantJoined: "tool -D=x --env NOVALUE --other a=b",
		},
		{
			name:       "kept keys stay readable",
			args:       Args{Prefixes: []string{"-D"}, Keep: []string{"gatling.simulationClass"}},
			command:    []string{"mvn", "-Dgatling.simulationClass=Shop", "-Dapi.key=k3y!"},
			wantJoined: "mvn -Dgatling.simulationClass=Shop -Dapi.key=***",
			wantValues: []string{"k3y!"},
		},
		{
			name:       "flag and prefix (jmeter --jmeterproperty k=v)",
			args:       Args{Flags: []string{"--jmeterproperty", "-J"}, Prefixes: []string{"-J"}},
			command:    []string{"jmeter", "--jmeterproperty", "a=1", "-J", "b=2", "-Jc=3"},
			wantJoined: "jmeter --jmeterproperty a=*** -J b=*** -Jc=***",
			wantValues: []string{"1", "2", "3"},
		},
		{
			name:       "a prefix ending in '=' (k6 --env=KEY=VALUE)",
			args:       Args{Flags: []string{"--env"}, Prefixes: []string{"--env="}},
			command:    []string{"k6", "run", "--env=TOKEN=abc123", "--env", "USER=alice", "--env=", "--env==s3cr3t"},
			wantJoined: "k6 run --env=TOKEN=*** --env USER=*** --env= --env==***",
			wantValues: []string{"abc123", "alice", "s3cr3t"},
		},
		{
			name:       "an empty key after a flag is masked (a value entered without a name)",
			args:       Args{Flags: []string{"--env-var"}, Keep: []string{""}},
			command:    []string{"newman", "--env-var", "=s3cr3t", "--env-var", "a=b"},
			wantJoined: "newman --env-var =*** --env-var a=***",
			wantValues: []string{"s3cr3t", "b"},
		},
		{
			name:       "the zero value matches nothing",
			command:    []string{"tool", "--env", "A=B"},
			wantJoined: "tool --env A=B",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := append([]string(nil), tt.command...)
			assert.Equal(t, tt.wantJoined, tt.args.Join(tt.command))
			assert.Equal(t, tt.wantValues, tt.args.Values(tt.command))
			assert.Equal(t, original, tt.command, "the command itself must not change")
		})
	}
}

func TestMasker(t *testing.T) {
	m := NewMasker("s3cr3t", "s3cr3t-and-more", "abc", "", "s3cr3t")
	assert.Equal(t, "token *** and ***, abc stays", m.Mask("token s3cr3t-and-more and s3cr3t, abc stays"))
	assert.Equal(t, "nothing here\n", m.Mask("nothing here\n"))

	m.Add("later-value")
	assert.Equal(t, "*** ***", m.Mask("later-value s3cr3t"))

	overlapping := NewMasker("abcd-efgh", "efgh-ijkl")
	assert.Equal(t, "x *** y", overlapping.Mask("x abcd-efgh-ijkl y"), "overlapping values are hidden as a whole")
	assert.Equal(t, "*** and ***", overlapping.Mask("abcd-efgh and efgh-ijkl"))

	var zero Masker
	assert.Equal(t, "s3cr3t", zero.Mask("s3cr3t"))
	var nilMasker *Masker
	assert.Equal(t, "s3cr3t", nilMasker.Mask("s3cr3t"))
}

func TestMaskerConcurrent(t *testing.T) {
	m := NewMasker("value-0")
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); m.Add("another-value") }()
		go func() { defer wg.Done(); _ = m.Mask("value-0 another-value") }()
	}
	wg.Wait()
	assert.Equal(t, "*** ***", m.Mask("value-0 another-value"))
}

func TestMaskHeaders(t *testing.T) {
	headers := http.Header{
		"Authorization": {"Bearer abc"},
		"Cookie":        {"session=1"},
		"X-Api-Key":     {"k"},
		"X-Auth-Token":  {"t"},
		"Client-Secret": {"s"},
		"Content-Type":  {"application/json"},
	}
	redacted := MaskHeaders(headers)
	assert.Equal(t, http.Header{
		"Authorization": {Mask},
		"Cookie":        {Mask},
		"X-Api-Key":     {Mask},
		"X-Auth-Token":  {Mask},
		"Client-Secret": {Mask},
		"Content-Type":  {"application/json"},
	}, redacted)
	assert.Equal(t, "Bearer abc", headers.Get("Authorization"), "the headers themselves must not change")
}

func TestMaskerMaskPartial(t *testing.T) {
	m := NewMasker("s3cr3t-token", "other")
	assert.Equal(t, "token=***", m.MaskPartial("token=s3cr3t-"), "the start of a value at the end is hidden")
	assert.Equal(t, "token=*** done", m.MaskPartial("token=s3cr3t-token done"))
	assert.Equal(t, "token=s3cr3t- done", m.MaskPartial("token=s3cr3t- done"), "only a trailing start is hidden")
	assert.Equal(t, "token=s3cr3t-", m.Mask("token=s3cr3t-"), "Mask leaves a trailing start alone")
	assert.Equal(t, "***", m.MaskPartial("s3cr3t-token"))
	assert.Equal(t, "", m.MaskPartial(""))
}

func TestMaskerMultiLineValue(t *testing.T) {
	m := NewMasker("-----BEGIN KEY-----\r\nMIIEvQIBADANBg\r\n-----END KEY-----\nab")
	assert.Equal(t, "***\n", m.Mask("MIIEvQIBADANBg\n"), "each line is hidden on its own")
	assert.Equal(t, "*** ***", m.Mask("-----BEGIN KEY----- -----END KEY-----"))
	assert.Equal(t, "***", m.Mask("-----BEGIN KEY-----\r\nMIIEvQIBADANBg\r\n-----END KEY-----\nab"), "the whole value too")
	assert.Equal(t, "ab", m.Mask("ab"), "lines shorter than MinLength are ignored")
}

func TestIsSecretName(t *testing.T) {
	for _, name := range []string{"API_KEY", "apiKey", "TOKEN", "K6_CLOUD_TOKEN", "client_secret", "PASSWORD", "DB_PASS", "passwd", "PWD",
		"credentials", "basicAuth", "Authorization", "COOKIE", "SESSION_ID", "BEARER", "jwt", "DSN"} {
		assert.True(t, IsSecretName(name), name)
	}
	for _, name := range []string{"", "users", "duration", "PROTOCOL", "LOG_LEVEL", "baseUrl", "rampUpMillis", "debug"} {
		assert.False(t, IsSecretName(name), name)
	}
}

func TestArgsSecretValues(t *testing.T) {
	args := Args{Flags: []string{"--env"}, Prefixes: []string{"-D"}, Keep: []string{"API_TOKEN_KEPT"}}
	command := []string{"tool", "--env", "API_KEY=s3cr3t", "--env", "PROTOCOL=https", "--env", "=no-name", "-Dpassword=hunter22",
		"-Dusers=1000", "--env", "API_TOKEN_KEPT=visible"}

	assert.Equal(t, []string{"s3cr3t", "hunter22"}, args.SecretValues(command), "only values whose key names a secret")

	urls := []string{"tool", "--env", "DATABASE_URL=postgres://app:db-pa55@db:5432/shop", "--env", "BASE_URL=https://shop.example.com",
		"--env", "PROXY=http://user@proxy:3128", "--env", "BROKEN=http://%zz"}
	assert.Equal(t, []string{"db-pa55"}, args.SecretValues(urls), "the password of a URL value, whatever its key")

	encoded := []string{"tool", "--env", "DATABASE_URL=postgres://app:p%40ss%2fw0rd@db/shop?x=a@b", "--env", "CACHE=redis://:s3cret99@r:6379"}
	assert.Equal(t, []string{"p@ss/w0rd", "p%40ss%2fw0rd", "s3cret99"}, args.SecretValues(encoded), "decoded and as written")
	assert.Equal(t, []string{"s3cr3t", "https", "no-name", "hunter22", "1000"}, args.Values(command))
	assert.Equal(t, "tool --env API_KEY=*** --env PROTOCOL=*** --env =*** -Dpassword=*** -Dusers=*** --env API_TOKEN_KEPT=visible",
		args.Join(command), "the command still hides every value")
}
