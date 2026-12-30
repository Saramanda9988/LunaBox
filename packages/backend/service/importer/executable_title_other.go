//go:build !windows

package importer

func ExecutableInfo(string) (string, string, string) { return "", "", "" }
