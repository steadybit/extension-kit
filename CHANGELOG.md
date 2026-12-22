# Changelog

## Unreleased

- feat(extmask): `IsSecretName` reports whether a variable or property name looks like it holds a secret (it contains `key`, `token`, `secret`, `pass`, `pwd`, `credential`, `auth`, `cookie`, `session`, `bearer`, `jwt` or `dsn`), and `Args.SecretValues` returns only the values of such arguments, plus the password of a URL value (`postgres://user:pw@host`). A value entered without a name stays hidden in the command, but not in the output. Use them to hide values in a tool's output: hiding every user value there also hides plain settings such as `users=1000` and garbles the output

## 1.13.6

- fix(extmask): `Args` also masks a value whose key is empty when it follows a flag (`--env-var =VALUE`) or a prefix ending in `=` (`--env==VALUE`), e.g. a value entered without a name. Before, it was logged in clear text and not hidden in the output
- chore(deps): `github.com/klauspost/compress` 1.20.5 → 1.21.0

## 1.13.5

- feat(extmask): hide user-supplied secrets in what an extension logs or returns as messages. `Args` names the command-line arguments that carry user values (`--env KEY=VALUE`, `--env=KEY=VALUE`, `-Dkey=value`): `Args.Join` gives the command for logging with those values as `***`, `Args.Values` returns them. `Masker` replaces known values in any text (`MaskPartial` also the start of a value at the end of an incomplete line), `MaskHeaders` / `IsSecretHeader` mask credential headers. Values shorter than 4 characters are not hidden.
- feat(extcmd): `CmdState.MaskValues` hides the given values in every line `GetLines` and `GetMessages` return, also when a line is still incomplete, so a tool that prints an environment variable or a header it was given doesn't put it into the execution log.
- chore(deps): OpenTelemetry (`otel` exporters 1.47.0 → 1.48.0, `otelhttp` 0.72.0 → 0.73.0, `proto/otlp` 1.11.1 → 1.12.0), `golang.org/x/sys` 0.50.0 → 0.51.0, `golang.org/x/net` 0.63.0 → 0.64.0 (indirect)

## 1.13.4

- fix: texts quote values and labels with double quotes instead of single quotes

## 1.13.3

- fix: the error titles extension-kit sets itself are sentence case, as `docs/wording.md` asks: `Internal server error` (an unexpected panic in a handler) and `Unknown error` (`WrapError` given a nil `ExtensionError` pointer).

## 1.13.2

- feat: `AsExtensionError(err, defaultTitle)` returns the `ExtensionError` in an error's chain however it was returned (as a value like `ToError` returns, as a pointer, or wrapped with `%w`), or wraps a plain error under `defaultTitle` with its text as the detail. The SDKs use it so the title an extension chose reaches the user instead of a generic one.
- fix: `WrapError` also finds an `ExtensionError` returned as a value or wrapped as one. Before, it used the error's whole text as the title.
- feat(extlogging): `Transitions` / `ReportTransition` log a recurring operation (a discovery, a poll loop) by key: WARN on the first failure and when the error changes, a reminder WARN every 15 minutes while it keeps failing with the same error, INFO once on recovery, and DEBUG for everything else. A failure stays visible in the log without a line on every interval. Two errors count as the same by the title and detail of an `ExtensionError`, or else by their text, with request ids, UUIDs, long hex ids, timestamps and the local port of a connection masked (`DefaultFingerprint`), so a cloud SDK error with a new request id, or a network error from a new connection, does not warn each time; set `Fingerprint` to compare differently. `Transitions.Observe` returns the decision and its level instead of logging, for callers that log their own line with more context. `Forget` / `ForgetTransition` stop tracking a key whose operation ended. The zero value of `Transitions` is usable.

## 1.13.1

- fix(extquery): an escaped marker (`\{{key}}`, `\[[key]]`) is accepted and matches the literal text `{{key}}` / `[[key]]`, as in the platform. Before, a query containing one was rejected as using a platform variable, so a discovery include/exclude filter copied from Steadybit (e.g. a Datadog monitor name with Datadog's `{{…}}` template variables) stopped the extension from starting.

- fix(exthttp): data race between `StopListen` (or the shutdown signal handler) and a server that is still starting. The global server wrapper was read and reset without holding a lock, so stopping the server before it began serving could also panic with a nil pointer dereference.

## 1.13.0

- feat: configurable bind address for the extension and health HTTP servers via `STEADYBIT_EXTENSION_BIND_ADDRESS` (or `exthttp.SetDefaultBindAddress`). `localhost` binds to `127.0.0.1` and `::1`; otherwise an IP address is expected. Unset keeps binding to all interfaces.

## 1.12.3

- chore(deps): `golang.org/x/net` 0.59.0 → 0.62.0 (CVE-2026-78661 in `x/net/html`; x/net is indirect in the extensions, so this raises their minimum with the next extension-kit bump), `golang.org/x/text` 0.42.0 → 0.43.0

## 1.12.2

- feat: new `exttls` package gives extensions one consistent way to reach third-party services that may be self-hosted behind self-signed certificates. `exttls.ClientConfig()` returns a `*tls.Config` and `exttls.Transport()` an `*http.Transport` (a clone of the default transport, keeping its dial and handshake timeouts) that honour `STEADYBIT_EXTENSION_INSECURE_SKIP_VERIFY=true` to skip certificate verification; `RootCAs` is left `nil`, so a custom CA mounted into the container and referenced via `SSL_CERT_DIR`/`SSL_CERT_FILE` is trusted through the system pool. An empty or invalid value keeps verification on rather than failing startup; disabling verification logs a warning once per process. See the README section "Connecting to services with self-signed certificates".
- chore(deps): `github.com/klauspost/compress` 1.20.0 → 1.20.3, `github.com/madflojo/testcerts` 1.5.0 → 1.5.1, `go.opentelemetry.io/otel/*` 1.46.0 → 1.47.0, `go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp` 0.71.0 → 0.72.0, `go.opentelemetry.io/proto/otlp` 1.11.0 → 1.11.1, `golang.org/x/sys` 0.48.0 → 0.49.0

## 1.12.1

- **Behaviour change** — `extotel` now defaults the OTLP protocol to `grpc` instead of the specification's `http/protobuf`. Every Steadybit deployment points at an OTLP/gRPC endpoint on port 4317 and the agent's own SDK defaults to gRPC, so an extension configured the way the agent is configured used to POST to a gRPC port and export nothing, silently. An endpoint copied from the agent now works as written; `http/protobuf` (port 4318) remains available by setting `OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf` explicitly.
- feat(extotel): extension spans record `experiment.execution.id`. The platform puts it into OpenTelemetry baggage and the agent propagates it on every call, but extensions never recorded it — so their spans could only be reached by opening the agent's trace, never by querying a tracing backend for everything a given run did. They are now queryable on their own with `{ span.experiment.execution.id = "<id>" }`. Only that one key is copied; baggage is arbitrary caller-supplied data, and copying all of it would put whatever an upstream service happened to set into the extension's telemetry.
- docs: the README documents OpenTelemetry tracing — what you get, how an extension author enables it, and the full `OTEL_*` table, including which port goes with which protocol and what an extension that configures the SDK itself has to do.

## 1.12.0

- feat: new `extotel` package initializes the OpenTelemetry SDK from the standard `OTEL_*` environment variables — call `extotel.InitOpenTelemetry()` once from `main()`; it returns an idempotent shutdown/flush function and registers an `extsignals` handler that flushes on SIGTERM/SIGINT. `exthttp.RegisterHttpHandler` now wraps every handler with `otelhttp`, so each incoming request produces a `METHOD /path` span. Tracing stays a noop — and free, a filter short-circuits ahead of the middleware's attribute and span work — until an OTLP endpoint is configured, so existing extensions are unaffected: set `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` (or the generic `OTEL_EXPORTER_OTLP_ENDPOINT`) plus `OTEL_SERVICE_NAME` to enable it. The transport defaults to `http/protobuf` per the OpenTelemetry specification, so exporting over gRPC (endpoint port 4317) requires `OTEL_EXPORTER_OTLP_PROTOCOL=grpc`. SDK errors and logs go through zerolog rather than plain text on stderr.
- feat(extquery): the query language supports `//` line comments, on their own line or trailing a query; the grammar change is copied from the platform, so every query that parsed before parses identically. Worth knowing: a query made up of nothing but comments has no tokens left, which makes it the *empty* query — and an empty query matches everything, so commenting a query out widens it rather than emptying it.
- fix(exthttp): `WaitForServe` could block forever once the server was already up. A waiter that had not acquired the lock before `listen()` broadcast missed the broadcast and then waited for an event that had already happened; it now loops on a `serving` predicate, so a late waiter observes the state instead.
- chore(deps): `github.com/klauspost/compress` 1.19.2 → 1.20.0, `github.com/stretchr/testify` 1.11.1 → 1.12.1, `golang.org/x/sys` 0.47.0 → 0.48.0

## 1.11.1

- feat: new `extquery` package parses and evaluates Steadybit target query language strings. `extquery.Validate(query)` / `ValidateAll(queries...)` return a `*ParseError` with line and column — intended for the queries extensions embed in their advice and action definitions (`AssessmentQueryApplicable`, `AssessmentQueryExclude`, `TargetSelection.TargetQuery`, `TargetSelectionTemplate.Query`), which are otherwise only checked by the platform once the extension is released. `extquery.Parse(query)` returns a reusable, concurrency-safe `Predicate` that matches against a target's attributes, so extensions can filter targets before they reach the agent; adapt attributes with `MapAttributes` or `AttributesFunc`. The parser is generated from the platform's ANTLR grammar and matching behaviour is pinned by a conformance corpus shared with the platform; see `extquery/README.md`.

## 1.11.0

- **Requires Go 1.26.5** (up from 1.25.0). Extensions must raise their own `go` directive and toolchain to build against this version.
- feat: `exthttp.Revision()`/`BumpRevision()` and `exthttp.RegisterRevisionedHandler` centralize the extension index ETag. The revision is seeded with a startup nonce and bumped whenever a kit registers/clears a describable element, so the agent's index-response cache invalidates on registration changes without relying on a process restart. Extensions can replace the hand-rolled `startedAt` + `IfNoneMatchHandler` boilerplate with `exthttp.RegisterRevisionedHandler("/", getExtensionList)`.
- chore(deps): `github.com/elastic/go-sysinfo` 1.15.4 → 1.15.5, `github.com/klauspost/compress` 1.18.6 → 1.19.0, `golang.org/x/sys` 0.45.0 → 0.46.0

## 1.10.8

- fix: reject a request with a 400 and stop processing when its body can't be read, instead of falling through and running the handler with a nil body after the response was already written (`exthttp` request-logging middleware)
- fix: `extutil.ToString`/`ToBool`/`ToKeyValue`/`ToStringArray` no longer panic on malformed (agent-supplied) config values — they return the zero value (or an error, for `ToKeyValue`) on a type mismatch, matching the other `To*` converters
- fix: `exthealth` no longer has a data race on the probes HTTP server pointer — it is assigned before the serving goroutine starts, so `StopProbes` and the shutdown signal handler can't race the assignment or read a nil server
- fix: `extsignals` recovers panics per signal handler (one misbehaving handler can no longer crash the dispatch goroutine and abort the remaining ordered shutdown handlers) and no longer panics on a non-`syscall.Signal`

## 1.10.7

- feat: add `extheartbeat` — a concurrency-safe heartbeat watchdog (`Monitor`/`Notify`) shared by the action- and preflight-kit SDKs, which previously each carried their own identical copy

## 1.10.6

- feat: add `CmdState.Wait()` and `CmdState.ExitCode()` to `extcmd` so extensions can read a command's exit code without racing the goroutine that reaps the process

## 1.10.5

- feat: add `extruntime.AdjustOOMScoreAdj()` to protect extensions from the Linux OOM killer
- Bump Go to 1.25.9

## 1.10.4

- fix: support pre-release identifiers in version strings returned by `extbuild.GetSemverVersionStringOrUnknown()`

## 1.10.3

- feat: apply timeout on requests with "Request-Timeout" header is present

## 1.10.2

- feat: support compression of http responses

## 1.10.1

- chore: update dependencies

## 1.10.0

- fix: incorrect error handling when loading CA certificates
- chore: update dependencies (golang 1.24)

## 1.9.0

- feat(exthttp): conditionally enable pprof handlers using `STEADYBIT_EXTENSION_ENABLE_PPROF`; deactivated by default

## 1.8.23

- chore(exthttp): add option to reduce the default logging for http handlers

## 1.8.22

- fix: prevent data races in signal handler registration

## 1.8.21

- chore: added method to remove signal handler (for testing purposes)

## 1.8.20

- feat: graceful extension shutdown

## 1.8.19

- fix: make ExtensionError.Error() include the detail

## 1.8.18

- feat: add WrapError()

a# 1.8.17

- fix: add dummy runtime info on windows

## 1.8.15

- feat: add error details to recovery handler
- feat: add MustHaveValue helper

## 1.8.14

- fix: host fqdn is not properly read

## 1.8.13

- add extruntime.getHostname to provide hostname and fqdn of host

## 1.8.12

- func to get UNameInformation

## 1.8.11

- prevent concurrent map writes in `extcmd`

## 1.8.10

- provide http handler to deal with ETags

## 1.8.9

- log gomaxprocs in debug information

## 1.8.8

- log properly formatted timestamps in json logs
- use structured logging for http request logging

## 1.8.7

- remove broken seccomp stuff from extruntime.LogRuntimeInformation

## 1.8.6

- add LogRuntimeInformation

## 1.8.5

- log tls errors on debug

## 1.8.4

- Support loading client certificates from directories

## 1.8.3

- reload tls server key pair if the file changes

## 1.8.2

- only log response body in trace level

## 1.8.1

- add seconds and milliseconds to log output

## 1.8.0

- add support for listening on unix domain sockets instead of TCP ports
- log output is now colorized by default if the output is a terminal; can be overriden using `STEADYBIT_LOG_COLOR`

## 1.7.17

- only log caller when using debug level

## 1.7.16

- Add Caller to logging
- Added extfile with some file helpers

## 1.7.15

- HTTP-Request-Logger: do not read multipart bodies

## 1.7.14

- added util methods mainly for tests (JsonMangle)

## 1.7.13


## 1.7.12

- reduces logging for http requests

## 1.7.11

- added util methods for type conversions

## 1.7.10

- logging for readiness state

## v1.7.9

- allow overriding port for probes to be overrinden via STEADYBIT_EXTENSION_HEALTH_PORT

## v1.7.8

- start liveness and readiness probe on different port

## v1.7.7

## v1.7.6

- add exthttp.LogRequestWithLevel

## v1.7.6

- default readiness probe is true
- use atomic variable for readiness switch

## v1.7.5

- don't use generics for the conversion helper
- added first draft of readiness and liveness probe helpers

## v1.7.4

- Let ExtensionError implement the error interface
- Set timeout for handlers if Request-Timeout header is set.

## v1.7.3

- Always log errors written as http response

## v1.7.2

- Don't print "0 bytes" when there is no request body

## v1.7.1

- Trim leading `v` character in `extbuild.GetSemverVersionStringOrUnknown()` for platform compatibility.

## v1.7.0

- Support `extbuild.ExtensionName`, `extbuild.Version` and `extbuild.Revision` to retrieve build information. You have to fill these fields at build time using:

     ```
     go build -ldflags="-X 'github.com/steadybit/extension-kit/extbuild.ExtensionName=extension-prometheus' -X 'github.com/steadybit/extension-kit/extbuild.Version=v1.0.0' -X 'github.com/steadybit/extension-kit/extbuild.Revision=e3f9616ba2e838d0d3a4472cd0d0cb2e39a06e8f'"
     ```
- Extensions can now call `extbuild.PrintBuildInformation()` within their `main()` function to generate useful debugging information.
- Extensions can now call `extbuild.GetSemverVersionStringOrUnknown()` to get a fitting version number for action and type definitions.

## v1.6.0

- Added a new utility function `Listen` to `exthttp` package to listen on a port and serve HTTP requests. The function also takes care of establishing an HTTPS
  server with mutual TLS when instructed to through environment variables.

## v1.5.0

- Support for the `STEADYBIT_LOG_FORMAT` env variable. When set to `json`, extensions will log JSON lines to stderr.

## v1.4.0

- adds conversion helper to `extconversion`. This is helpful to encode and decode ActionKit's state.

## v1.3.2

- debug messages in `exthttp` are missing the request ID.

## v1.3.1

- stack overflow error in logging HTTP writer

## v1.3.0

- `exthttp` will now log request and response bodies on debug level.

## v1.2.0

- the active log level can now be configured through the `STEADYBIT_LOG_LEVEL` environment variable.

## v1.1.0

- add utilities to work with child processes across incoming HTTP calls, e.g., for ActionKit users

## v1.0.1

- fix missing conditional when logging errors

## v1.0.0

- Initial release
