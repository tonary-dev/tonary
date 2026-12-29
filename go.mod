module github.com/tonary-dev/tonary

go 1.27

// npm packages may contain Go files, which are not part of this module.
ignore ./web/node_modules

require (
	connectrpc.com/connect v1.21.0
	github.com/jackc/pgx/v5 v5.14.1
	google.golang.org/protobuf v1.36.12
)

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	golang.org/x/text v0.41.0 // indirect
)
