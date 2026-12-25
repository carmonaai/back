//go:build !linux

package main

import "errors"

// The agent runs only in its Linux image; on any other system the readings are unknown, and a check that needs them says so.
var errNoSpaceInfo = errors.New("no space information on this system")

func freeBytes(string) (uint64, error) { return 0, errNoSpaceInfo }

func memAvailable() (uint64, error) { return 0, errNoSpaceInfo }

func memTotal() (uint64, error) { return 0, errNoSpaceInfo }
