package system

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

type MemoryStats struct {
	TotalMem     uint64
	AvailableMem uint64
	FreeMem      uint64
	UsedMem      uint64
	UsedPercent  float64
}

func GetMemory() (MemoryStats, error) {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return MemoryStats{}, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var stats MemoryStats
	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "MemTotal") {
			parts := strings.Fields(line)
			stats.TotalMem, _ = strconv.ParseUint(parts[1], 10, 64)
		} else if strings.HasPrefix(line, "MemAvailable") {
			parts := strings.Fields(line)
			stats.AvailableMem, _ = strconv.ParseUint(parts[1], 10, 64)
		} else if strings.HasPrefix(line, "MemFree") {
			parts := strings.Fields(line)
			stats.FreeMem, _ = strconv.ParseUint(parts[1], 10, 64)
		}
	}

	stats.UsedMem = stats.TotalMem - stats.FreeMem
	stats.UsedPercent = (float64(stats.UsedMem) / float64(stats.TotalMem)) * 100.00

	return stats, nil
}
