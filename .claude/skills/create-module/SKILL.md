---
name: create-module
description: Create a new feature module in this Go template (domain, use cases, HTTP and Postgres adapters, migration) and wire it into the app. Use when adding a new resource or business area such as products, orders, or categories.
---

# Create a module

If the feature belongs to an existing module, use the `add-endpoint` skill instead.

1. Generate it. The name is singular `snake_case`. The table defaults to the name plus `s`, so pass `table` for an irregular plural.

   ```bash
   make module name=product
   make module name=category table=categories
   ```

   The `product` example compiles and has `POST /api/product`, `GET /api/product/:id`, one test, and a migration for the table `products`.

2. Wire it into `internal/app`. The generator prints these lines.
   - `app.go`, struct `Stores`: `Products productapp.Repository`
   - `app.go`, list `modules`: `product.New(stores.Products),`
   - `run.go`, function `PostgresStores`: `Products: productpostgres.NewRepository(db),`

   Import aliases are `productapp` for `application` and `productpostgres` for `adapter/postgres`.

3. Provide an in-memory store. `onEveryStore` in `internal/app/app_test.go` builds `Stores` by hand, so a missing field is a nil interface that panics when called. In `internal/testkit/memory.go`, add a map to `Memory`, create it in `NewMemory`, and copy and restore it in `WithinTransaction` like the other maps, otherwise rollbacks go untested. Then add `MemoryProducts` and set it in `onEveryStore`.

4. Shape the feature from the inside out: `domain`, then `application`, then `adapter/postgres` with the migration, then `adapter/http`. Replace the sample `Name` field where it does not fit, in the test as well.

5. Decide who may call each route. Generated routes only require a login. For admin routes use `guard.HasRole(contract.RoleAdmin)` with the `contract` package of the `user` module.

6. Add scenarios to `internal/app`, following the `write-tests` skill, then run the checks listed in `AGENTS.md`.
