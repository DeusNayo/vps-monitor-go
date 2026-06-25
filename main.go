package main

import (
	"time"

	"github.com/DeusNayo/vps-monitor-go/internal/display"
	"github.com/DeusNayo/vps-monitor-go/internal/docker"
	"github.com/DeusNayo/vps-monitor-go/internal/system"
)

func main() {
	ticker := time.NewTicker(2 * time.Second)
	for {
		mem, _ := system.GetMemory()
		containers, _ := docker.GetDockerStats()
		display.Render(mem, containers)
		<-ticker.C
	}
}
