# kego
Log-structured storage engine based on Bitcask's design

> [!NOTE]
> This project is not ready for production. Currently it is just a learning exercise.

## Code organization

Package `engine` contains the key value store.
Package `server` contains a naive implementation of a Redis-compatible server that supports `GET`, `SET`, `DEL` and `PING` operations.
