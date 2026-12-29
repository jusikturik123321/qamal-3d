//go:build !windows

package main

func launchWindow(_ string, done chan struct{}) bool {
	if done != nil {
		close(done)
	}
	return false
}
