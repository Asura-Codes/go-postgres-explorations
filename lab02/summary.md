# Lab 02: Relations, a transaction and a category tree

A media library stores assets, categories and tags per tenant. Foreign keys keep the relations correct,
and a recursive query prints the categories as a tree.

## Key points

- An asset and its tags are stored in one transaction: if one tag does not exist, nothing is stored.
- Foreign keys include `tenant_id`, so a row cannot point to a row of another tenant.
- `WITH RECURSIVE` starts at the categories without a parent and walks down level by level.

## Output

```text
Assets: 2
Categories: 4
- [1] Photography (assets: 1)
  - [3] Portraits (assets: 0)
    - [4] Studio (assets: 1)
- [2] Vector Art (assets: 0)
ERROR:  new row violates row-level security policy for table "tags"
```

## Notes

The database does not stop a cycle in the category tree. The program has no command that changes a parent.
The URLs of the assets are only text; no files are stored.
