# vac-sqlite

Inspect a SQLite database file and plan an incremental vacuum without opening
the database or linking a driver. The header is read directly, so page size,
page count, and freelist depth come straight from the file.

go run . app.db --pages 200

Output shows pages before and after, how many passes of
`PRAGMA incremental_vacuum(N)` are needed, and the bytes the freelist holds.
Pass `--sql` to print the statements, `--json` for machine output.
