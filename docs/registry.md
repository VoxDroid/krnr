# Registry

The registry package (`internal/registry`) provides CRUD, tagging, search, and version-history operations over `CommandSet`, `Command`, and `Version` models backed by SQLite.

## Key Functions
- `NewRepository(db *sql.DB) *Repository` — construct a repository.
- `(*Repository) CreateCommandSet(name string, description, authorName, authorEmail *string, initialCommands []string) (int64, error)` — create a named workflow with initial commands and optional metadata.
- `(*Repository) AddCommand(commandSetID int64, position int, cmd string) (int64, error)` — append a command to a set.
- `(*Repository) GetCommandSetByName(name string) (*CommandSet, error)` — fetch a set, its ordered commands, author metadata, and `Tags`.
- `(*Repository) ListCommandSets() ([]CommandSet, error)` — list sets with author metadata and `Tags`.
- `(*Repository) UpdateCommandSet(...)` / `UpdateCommandSetAndReplaceCommands(...)` / `ReplaceCommands(...)` — update metadata, tags, or commands and record a version snapshot.
- `(*Repository) DeleteCommandSet(name string) error` — delete a command set and its commands.
- `(*Repository) AddTagToCommandSet(commandSetID int64, tag string) error` / `RemoveTagFromCommandSet` / `ListTagsForCommandSet` / `ListCommandSetsByTag`.
- `(*Repository) SearchCommandSets(query string) ([]CommandSet, error)` — case-insensitive substring search (with escaped SQL `LIKE` wildcards) across names, descriptions, commands, and tags (`Tags` field is populated by `GetCommandSetByName` and `ListCommandSets`).
- `(*Repository) ListVersionsByName` / `ApplyVersionByName` / `DeleteVersionByName` / `GetVersion` — inspect, roll back, or delete command set versions.
