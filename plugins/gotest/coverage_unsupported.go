//go:build !linux

package main

func coverageEnabled([]string) bool { return false }

func enrich(string, string, *observer) bool { return false }
