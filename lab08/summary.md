# Lab 08: Full-text search and search with typing errors

Full-text search finds documents by their words, and `pg_trgm` finds titles that are spelled almost like the search
text. Both run under row-level security, so each tenant searches only its own documents.

## Key points

- Full-text search compares word stems, so a search for `index` finds `indexes`.
- The language of a document decides how words are cut to stems, so the search names a language.
- Trigram similarity compares groups of three characters, and `%` keeps titles with a similarity of 0.3 or more.

## Output

```text
  0.2432 | PostgreSQL Performance | GIN <b>indexes</b> help full-text search in PostgreSQL.
--- 4. Tenant A searches titles with two typing errors: 'Postgre Preformance'
  0.5185 | PostgreSQL Performance
Error: document not found
Rows changed: 0
Insert for tenant A: refused by row-level security
```

## Notes

The lab has only four documents and does not show that its GIN indexes are used. The similarity is measured against the
whole title, so a single short word often scores too low. Snippets contain the stored text unchanged: a web page must
escape it before showing the `<b>` tags.
