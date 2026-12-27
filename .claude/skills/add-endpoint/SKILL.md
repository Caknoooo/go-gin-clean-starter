---
name: add-endpoint
description: Add or change an HTTP endpoint or use case in an existing module of this Go template, across the domain, application, Postgres, and HTTP layers. Use when extending the user or auth module or any module created earlier.
---

# Add an endpoint

Work from the inside out. Skip the layers that do not change.

1. **Domain.** Put business rules in methods on the entity. Declare expected failures in `domain/errors.go` with `fault.New`.

2. **Application.** Add a method to the service. It takes `context.Context` first, receives and returns domain types or small structs, and knows nothing about HTTP or SQL. When it needs new data, add a method to the interface in `application/ports.go`.

3. **Stores.** A changed port has two implementations to update:
   - `adapter/postgres/repository.go`, using `postgres.Conn(ctx, r.db)` and returning domain errors
   - `internal/testkit/memory.go`, with the same behaviour and the same errors

4. **HTTP.** In `adapter/http`:
   - add request and response structs, with `json` and `binding` tags
   - add the handler method in this shape:

   ```go
   func (h *Handler) rename(ctx *gin.Context) {
   	request, ok := httpx.Bind[RenameRequest](ctx)
   	if !ok {
   		return
   	}

   	item, err := h.service.Rename(ctx.Request.Context(), httpx.CurrentPrincipal(ctx).UserID, request.Name)
   	if err != nil {
   		httpx.Fail(ctx, http.StatusBadRequest, "failed rename product", err)
   		return
   	}
   	httpx.OK(ctx, "success rename product", toResponse(item))
   }
   ```

   - register it in `RegisterRoutes` with the right guard

5. **Access.** Test every role: without a token (401), without permission (403), and allowed. When a route takes an `:id`, make sure a user cannot reach the data of someone else.

6. **Tests and docs.** Follow the `write-tests` skill, and add the endpoint to the table in `README.md`.

Several writes that must succeed together belong in one `Transactor.WithinTransaction`. Do slow work that is not a database call outside of it.
