//go:build !linux && !windows

package main

func targetName() string {
	return "other target"
}
