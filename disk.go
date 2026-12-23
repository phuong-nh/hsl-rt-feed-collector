package main

import (
	"fmt"
	"log"
	"syscall"
)

func diskFull(dir string, minFreeGB float64) (bool, error) {
	var fs syscall.Statfs_t
	if err := syscall.Statfs(dir, &fs); err != nil {
		return false, fmt.Errorf("check disk space: %w", err)
	}
	freeGB := float64(fs.Bavail) * float64(fs.Bsize) / 1e9
	if freeGB >= minFreeGB {
		return false, nil
	}
	log.Printf("Disk almost full: %.1f GB free, minimum %.1f GB", freeGB, minFreeGB)
	return true, nil
}
