`engine` implements a simple Bitcask-inspired key value storage engine.

## Features

- Append-only logs. Good for write-heavy workloads.
- Logs are not sorted. Not optimized for range queries.
- One in-memory hash-table per segment file that maps keys to disk position. All keys must fit in memory.
- Compaction and merge process on old segment files.
