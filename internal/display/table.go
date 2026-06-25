package display

import (
	"fmt"
	"strings"

	"github.com/DeusNayo/vps-monitor-go/internal/docker"
	"github.com/DeusNayo/vps-monitor-go/internal/system"
)

func ClearScreen() {
	fmt.Print("\033[H\033[2J")
}

func Render(mem system.MemoryStats, containers []docker.ContainerStats) {
	ClearScreen()
	totalGB := float64(mem.TotalMem) / 1024 / 1024
	usedlGB := float64(mem.UsedMem) / 1024 / 1024
	// Header
	fmt.Println("═══════════════════════════════════════")
	fmt.Println("	      VPS MONITOR")
	fmt.Println("═══════════════════════════════════════")
	fmt.Println("")
	// System stats section
	fmt.Printf("Memory  %.1f GB / %.1f GB  %.1f%%", usedlGB, totalGB, mem.UsedPercent)
	fmt.Println("")
	fmt.Println("")
	fmt.Println(progressBar(mem.UsedPercent, 30))
	fmt.Println("")
	fmt.Println("")
	// Container table with column headers
	fmt.Println("CONTAINERS")
	for _, c := range containers {
		// Each container as a row
		fmt.Printf("%-15s %-12s %-10s %s\n", c.Name, c.ID, c.State, c.Status)
	}

}

func progressBar(percent float64, width int) string {
	filled := int(percent / 100 * float64(width))
	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	return bar
}
