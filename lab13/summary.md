# Lab 13: One schema and one role per tenant

Onboarding creates a schema, a table and a database role for each tenant in one transaction. A tenant works over a
connection of its own role, which has rights only on its own schema.

## Key points

- PostgreSQL refuses access to another schema with `permission denied`, even if the program asks for it.
- Identifiers cannot be query parameters, so they are quoted with `pgx.Identifier` or `format('%I')`.
- A unique schema name and a limit of 63 bytes keep two tenants from getting the same schema.

## Output

```text
onboarded "Acme Corp": schema and role "tenant_acme_corp"
"Acme Corp" reads: 1000.50 (Consulting)
Error: ERROR: permission denied for schema tenant_globex_inc (SQLSTATE 42501)
Error: the name or the schema tenant_acme_corp is already taken
tenants in the list: 3
```

## Notes

Onboarding uses the superuser, and the passwords are examples given on the command line. Every role can still see the
names of all schemas and roles in the system catalogs. A change of the tenant table has to be applied to every schema.
