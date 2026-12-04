//go:build !windows && !linux

package main

func updateMethod() string { return "" }

func applyUpdate(method, path string) error { return errNoUpdate }
