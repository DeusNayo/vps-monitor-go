package docker

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strings"
)

type ContainerStats struct {
	ID       string
	Name     string
	State    string
	Status   string
	CPUPerc  float64
	MemUsage uint64
	MemLimit uint64
}

type containerResponse struct {
	Id     string   `json:"Id"`
	Names  []string `json:"Names"`
	State  string   `json:"State"`
	Status string   `json:"Status"`
}

func GetDockerStats() ([]ContainerStats, error) {

	client := &http.Client{
		Transport: &http.Transport{
			DialContext: func(_ context.Context, _, _ string) (net.Conn, error) {
				return net.Dial("unix", "/var/run/docker.sock")
			},
		},
	}

	resp, err := client.Get("http://localhost/containers/json?all=true")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var containers []containerResponse
	err = json.NewDecoder(resp.Body).Decode(&containers)
	if err != nil {
		return nil, err
	}

	var stats []ContainerStats
	for _, c := range containers {
		name := c.Names[0]
		name = strings.TrimPrefix(name, "/")

		stats = append(stats, ContainerStats{
			ID:     c.Id[:12],
			Name:   name,
			State:  c.State,
			Status: c.Status,
		})
	}
	return stats, nil
}
