# promy-go-kit — Yokai-aware shared Go code for the Promy fleet

[![CI](https://github.com/tclavelloux/promy-go-kit/actions/workflows/ci.yml/badge.svg)](https://github.com/tclavelloux/promy-go-kit/actions/workflows/ci.yml)

<!-- TOC -->
* [Overview](#overview)
* [Architecture](#architecture)
* [Boundaries](#boundaries)
* [Resources](#resources)
<!-- TOC -->

## Overview

Go library of the shared code that two or more Go repositories of the fleet use.

**Module:** `github.com/tclavelloux/promy-go-kit`

```bash
go get github.com/tclavelloux/promy-go-kit
```

### Implemented

- `fxotlphttp`: exports Yokai traces over OTLP/HTTP when `modules.trace.processor.type: otlp-http`. Endpoint, headers and protocol come only from the standard `OTEL_EXPORTER_OTLP_*` variables. Decision: [promy-steering#16](https://github.com/tclavelloux/promy-steering/issues/16).
- `echoauth`: Echo authentication shared by the HTTP services: Firebase ID-token and API-key authenticators, chain, and strict or optional middlewares that put the caller identity in the Echo context.

### Planned

- Nothing yet. Add a package only when two or more services need the same Yokai-aware code.

## Architecture

### Project Structure

```
fxotlphttp/
├── module.go        # Module, DecorateTracerProviderFactory, Factory
├── module_test.go   # fx app tests against an httptest OTLP receiver
├── export_test.go   # swaps the exporter constructor in tests
└── testdata/        # Yokai config for the tests

echoauth/
├── identity.go      # Identity, Authenticator, method and context-key constants
├── firebase.go      # Firebase ID-token authenticator, behind a tokenVerifier seam
├── apikey.go        # constant-time X-API-Key authenticator
├── chain.go         # first identity wins, hard error short-circuits
├── noop.go          # declines every request
├── require.go       # RequireCredentials: a declined request becomes 401
├── middleware.go    # AuthMiddleware (strict, optional) and the typed wrappers
├── *_test.go
└── echoauthtest/     # TestAuthenticator: trusts X-Test-Firebase-* headers, test bootstrap only
```

### fxotlphttp

- `Module` is a root-level `fx.Options` holding one `fx.Decorate` on `trace.TracerProviderFactory`. Not an `fx.Module`: fx scopes a decorator to its declaring module, and Yokai's trace module consumes the factory.
- Yokai maps the unknown `otlp-http` type to its noop processor; the decorated factory appends an `otlptracehttp` batch span processor next to it.
- `otlp-http` with no `OTEL_EXPORTER_OTLP_ENDPOINT` or `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT`: logs a warning, exports nothing, never fails boot.
- Exporter construction fails: logs a warning and builds the provider without the OTLP processor.
- Any other processor type: factory returned unchanged.
- Shutdown: Yokai's trace module flushes and shuts down every registered processor.

### echoauth

- `Authenticator` returns `(nil, nil)` for "no credentials", including a Firebase request without an `Authorization` header; a malformed header, an invalid token or a wrong key is a hard error that short-circuits a chain.
- `RequireCredentials` turns a declined request into a 401: the env Firebase and dual middlewares use it to answer `missing authorization header`.
- `NewAuthMiddleware` is strict: a nil identity returns 401. `NewOptionalAuthMiddleware` passes it through; use it only where downstream authorization fails closed.
- Env constructors fail on missing `API_KEY` or `FIREBASE_SERVICE_ACCOUNT_JSON` outside `dev`/`test`; in `dev`/`test` a missing Firebase credential yields a noop authenticator.
- `FirebaseAuthMiddleware`, `APIKeyMiddleware` and `DualAuthMiddleware` are distinct types so fxhttpserver's middleware lookup (`PkgPath+Name`) does not collide with a service's own.

## Boundaries

### Public API

| Symbol | Purpose |
|---|---|
| `fxotlphttp.Module` | fx option that enables OTLP/HTTP export |
| `fxotlphttp.ProcessorType` | `otlp-http`, the config value that enables it |
| `fxotlphttp.Factory` | decorated `trace.TracerProviderFactory` |
| `echoauth.Authenticator`, `echoauth.Identity` | caller-identity contract |
| `echoauth.NewFirebaseAuthenticator`, `NewFirebaseAuthenticatorFromEnv` | Firebase ID-token authenticator |
| `echoauth.NewAPIKeyAuthenticator`, `NewAPIKeyAuthenticatorFromEnv` | API-key authenticator |
| `echoauth.NewChainAuthenticator`, `NewNoopAuthenticator`, `RequireCredentials` | chain, fail-closed fallback, required-credential wrapper |
| `echoauthtest.NewTestAuthenticator` | header-trusting test double, test bootstrap only |
| `echoauth.NewAuthMiddleware`, `NewOptionalAuthMiddleware` | strict and optional middleware |
| `echoauth.NewFirebaseAuthMiddleware`, `NewAPIKeyMiddleware`, `NewDualAuthMiddleware`, `NewDualAuthMiddlewareWith` | typed middlewares for fxhttpserver |
| `echoauth.ContextKeyUID`, `ContextKeyAuthMethod`, `ContextKeyEmail` | Echo context keys set on success |

### Downstream (repos that import this module)

| Package | Consumers |
|---|---|
| `fxotlphttp` | [promy-template-go](https://github.com/tclavelloux/promy-template-go), [promy-product](https://github.com/tclavelloux/promy-product), [promy-user](https://github.com/tclavelloux/promy-user), [promy-crm](https://github.com/tclavelloux/promy-crm), [promy-subscription](https://github.com/tclavelloux/promy-subscription), [promy-identifier](https://github.com/tclavelloux/promy-identifier) |
| `echoauth`, `echoauthtest` | [promy-product](https://github.com/tclavelloux/promy-product), [promy-user](https://github.com/tclavelloux/promy-user), [promy-crm](https://github.com/tclavelloux/promy-crm), [promy-subscription](https://github.com/tclavelloux/promy-subscription) |

### Not owned by this library

- Span, propagation and logging conventions: `~/.claude/rules/yokai-go-observability.md`.
- Event bus (Redis Streams publish/subscribe): [promy-event-bus](https://github.com/tclavelloux/promy-event-bus).

## Resources

- [HOWTO.md](HOWTO.md): wiring, configuration, development
- [CHANGELOG.md](CHANGELOG.md)
- [Fleet architecture](https://github.com/tclavelloux/promy-steering/blob/main/ARCHITECTURE.md)

<!-- readme-updated-at: b33cf01 -->
