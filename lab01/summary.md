# Lab 01: Tenant isolation with row-level security

A small HR program stores departments and employees of several companies (tenants) in the same tables.
PostgreSQL row-level security lets each tenant see and change only its own rows.

## Key points

- The program connects as `hr_app_user`, which does not own the tables, so the policies apply to it.
- Each transaction sets `app.current_tenant` with `set_config(..., true)`; the value ends with the transaction.
- `ON DELETE SET NULL (department_id)` keeps the employee when the department is deleted.

## Output

```text
Employees: 0
Departments: 0
Error: employee 1: not found
ERROR:  new row violates row-level security policy for table "departments"
Department 1 deleted
- [1] John Doe, department none, salary 75000.00
```

## Notes

The tenant comes from the variable `TENANT_ID`; there is no login. A database user who can run any SQL can set
`app.current_tenant` to another tenant, so the program must be the only one who chooses it.
The column list after `SET NULL` needs PostgreSQL 15 or newer.
