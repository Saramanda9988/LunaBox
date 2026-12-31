//go:build !linux

package main

func steamCommand([]string) (int, bool) { return 0, false }
