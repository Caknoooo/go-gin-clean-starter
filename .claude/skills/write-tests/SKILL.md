---
name: write-tests
description: Write, fix, or run tests in this Go template, using the shared scenarios that run against both in-memory stores and PostgreSQL. Use when adding behaviour, fixing a bug, or when a test fails.
---

# Write tests

| What changed | Where to test |
|---|---|
| Endpoint, access rule, or flow across modules | `internal/app`, with `onEveryStore` |
| Business rule with many cases | `_test.go` next to the domain or application package |
| Platform code | `_test.go` in the same platform package |

## Endpoint scenarios

`onEveryStore` runs a scenario twice: with in-memory stores, and with Postgres when `TEST_DATABASE_URL` is set. Each Postgres run gets its own schema with all migrations applied.

```go
func TestMeReturnsCaller(t *testing.T) {
	onEveryStore(t, func(t *testing.T, stores app.Stores) {
		h := newHarness(t, stores)
		user := h.create("alice", regularRole)

		assert.Equal(t, http.StatusUnauthorized, h.call(http.MethodGet, "/api/user/me", nil, "").Code)
		res := h.call(http.MethodGet, "/api/user/me", nil, h.accessToken(user))
		assert.Equal(t, http.StatusOK, res.Code, res.Body)
		assert.Contains(t, res.Body, user.Email)
	})
}
```

- `h.create` stores a user directly and cannot log in. Use `h.register()` and `h.mustLogin()` when the test needs a password or a refresh token.
- Outgoing email lands in `h.inbox`. `h.inbox.lastToken(t)` returns the token from the last message.
- To simulate a failing dependency, wrap a store as `failingSessions` does.
- For a new module, add its in-memory store as step 3 of the `create-module` skill describes.

## Rules

- For a bug, write the failing test first and watch it fail for the right reason.
- Check the stored state as well as the status code, including that nothing changed when a request is rejected.
- An in-memory store must return the same errors as the Postgres one.
- Do not use `time.Sleep`, fixed ports, or an external service.

## Run

```bash
make test                                       # in-memory only, Postgres scenarios are skipped
make test-integration                           # everything, needs Docker
go test ./internal/app -run TestMeReturnsCaller # one test
```

A passing `make test` does not cover SQL. Say so if you could not run `make test-integration`.
