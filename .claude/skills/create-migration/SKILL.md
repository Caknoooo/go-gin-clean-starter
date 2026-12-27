---
name: create-migration
description: Create or change the PostgreSQL schema of this Go template with versioned SQL migrations. Use when adding tables, columns, indexes, or constraints, or when a migration fails.
---

# Create a migration

1. Generate the pair of files.

   ```bash
   make migrate-create name=create_posts_table
   make migrate-create name=add_price_to_products
   ```

   `create_<table>_table` starts with a `CREATE TABLE`. Any other name starts with `SELECT 1;`, which you replace.

2. Write the `.up.sql` and a `.down.sql` that reverses it exactly.
   - Primary keys: `id uuid PRIMARY KEY DEFAULT gen_random_uuid()`
   - Timestamps: `created_at` and `updated_at` as `timestamptz NOT NULL DEFAULT now()`
   - Money: `numeric` or `bigint` in the smallest unit, never a float
   - Index names: `idx_<table>_<column>`. Index every column used to filter or join, including ids that point to another table.
   - Do not add a foreign key to a table owned by another module unless the user asks for it. Store the id in a plain `uuid` column.

3. Update the record struct in the module's `adapter/postgres/repository.go`, and the mapping to and from the domain entity.

4. Keep it safe for a running application, because old and new versions overlap during a deploy.
   - Add a column as nullable or with a default.
   - Rename or drop in a later release, once no code uses the old name.
   - Each migration runs inside a transaction, so `CREATE INDEX CONCURRENTLY` does not work here.

5. Test it with `make test-integration`, which applies every migration to an empty Postgres. It does not run your `.down.sql`. To check that too, ask before running `make migrate` and `make migrate-rollback`, because they change the database in `.env`.

Never edit a migration that has been committed or applied. Add a new one.
