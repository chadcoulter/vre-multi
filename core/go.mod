module github.com/chadcoulter/hermes-rewrite/core

go 1.23.0

// cgo links to ../vre/target/release/libvre.so
// CGO_LDFLAGS=-L../vre/target/release -lvre
// CGO_CFLAGS=-I../vre/include