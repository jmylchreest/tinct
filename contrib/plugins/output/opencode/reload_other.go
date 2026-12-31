//go:build !linux

package main

import "context"

const reloadMethod = "none"

// Without a way to verify a live handler, leave the session untouched.
func reloadTerminals(context.Context) error { return nil }
