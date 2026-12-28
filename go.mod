module github.com/tonary-dev/tonary

go 1.27

// npm packages may contain Go files, which are not part of this module.
ignore ./web/node_modules

require (
	connectrpc.com/connect v1.21.0
	google.golang.org/protobuf v1.36.12
)
