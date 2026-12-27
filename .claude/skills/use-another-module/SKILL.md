---
name: use-another-module
description: Let one module of this Go template use data or behaviour owned by another module without breaking the module boundary. Use when a feature needs information from another module, or when the architecture test reports that modules may only reach each other through contract packages.
---

# Use another module

A module may import only the `contract` package of another module. `auth` using `user` is the example to copy.

1. **Look for an existing contract** in `internal/modules/<owner>/contract/`. The `user` module already offers `contract.Accounts`. If it has what you need, go to step 4.

2. **Define the contract** in the owner module. Describe what callers need, not how it is stored.

   ```go
   type Product struct {
   	ID    uuid.UUID
   	Name  string
   	Price int64
   }

   type Catalog interface {
   	FindByID(ctx context.Context, id uuid.UUID) (Product, error)
   }
   ```

   Declare its errors there with `fault.New`. Do not import the owner's `domain`, and never expose secrets such as a password hash.

3. **Implement it** in the owner's `application` package, mapping domain types and domain errors to the contract, as `internal/modules/user/application/accounts.go` does. Expose it from `module.go`, like `Accounts()`.

4. **Use it** in the other module: accept the contract interface in the constructor of the application service. Translate contract errors with `errors.Is` when the caller needs a different message.

5. **Connect them** in `internal/app/app.go`: build the owner first, then pass `owner.Catalog()` to the module that needs it.

Two modules that need each other are a sign of a wrong boundary. Move the shared part into one of them, or let a third module coordinate both.

For lists, add a contract method that takes many ids. Do not call the contract once per row.
