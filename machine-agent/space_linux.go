package main

import (
	"os"
	"syscall"
)

// freeBytes is what a process may still write under dir: the blocks available to it times the block size.
func freeBytes(dir string) (uint64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return 0, err
	}
	return uint64(st.Bavail) * uint64(st.Bsize), nil
}

// memTotal is the memory of the agent's container: see totalMemory.
func memTotal() (uint64, error) {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, err
	}
	limit, _ := os.ReadFile("/sys/fs/cgroup/memory.max") // no file: no limit
	return totalMemory(string(b), string(limit))
}

// memAvailable is the MemAvailable line of /proc/meminfo, in bytes.
func memAvailable() (uint64, error) {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, err
	}
	return parseMeminfo(string(b), "MemAvailable")
}
