//go:build tools

// Package tools keeps the modules that the golinq command needs in go.mod.
// The command writes a small program that imports the database drivers of
// both databases it supports, and go mod tidy would drop the ones that
// dockyard doesn't use.
package tools

import (
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
)
