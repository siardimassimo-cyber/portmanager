package main

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func getProcesses() ([]Process, error) {
	cmd := exec.Command("lsof", "-i", "-P", "-n")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to run lsof: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	processMap := make(map[int]*Process)

	for _, line := range lines[1:] {
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 9 {
			continue
		}

		name := fields[0]
		pid, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}

		protocol := fields[7]
		address := fields[8]

		port := ""
		if strings.HasPrefix(address, "[") {
			// IPv6 address: [ipv6]:port
			closeBracket := strings.Index(address, "]")
			if closeBracket != -1 && len(address) > closeBracket+1 {
				rest := address[closeBracket+1:]
				if strings.HasPrefix(rest, ":") {
					port = rest[1:]
					if strings.Contains(port, "->") {
						portParts := strings.Split(port, "->")
						port = portParts[0]
					}
				}
			}
		} else if strings.Contains(address, ":") {
			// IPv4 address: ip:port
			parts := strings.Split(address, ":")
			if len(parts) >= 2 {
				port = parts[len(parts)-1]
				if strings.Contains(port, "->") {
					portParts := strings.Split(port, "->")
					port = portParts[0]
				}
			}
		}

		if port == "" || port == "*" {
			continue
		}

		if protocol != "TCP" && protocol != "UDP" {
			continue
		}

		if _, exists := processMap[pid]; !exists {
			processMap[pid] = &Process{
				PID:     pid,
				Name:    name,
				Ports:   []string{},
				Command: fields[0],
			}
		}

		if protocol == "TCP" || protocol == "UDP" {
			found := false
			for _, existingPort := range processMap[pid].Ports {
				if existingPort == port {
					found = true
					break
				}
			}
			if !found {
				processMap[pid].Ports = append(processMap[pid].Ports, port)
			}
		}
	}

	processes := make([]Process, 0, len(processMap))
	for _, proc := range processMap {
		processes = append(processes, *proc)
	}

	return processes, nil
}

func FindProcessByPort(port int) (*Process, error) {
	processes, err := getProcesses()
	if err != nil {
		return nil, err
	}

	for _, proc := range processes {
		for _, p := range proc.Ports {
			if p == strconv.Itoa(port) {
				return &proc, nil
			}
		}
	}

	return nil, fmt.Errorf("no process found on port %d", port)
}

func KillProcessOnPort(port int) error {
	proc, err := FindProcessByPort(port)
	if err != nil {
		return err
	}

	cmd := exec.Command("kill", "-9", strconv.Itoa(proc.PID))
	return cmd.Run()
}

func FindPortsByProcessName(name string) ([]Process, error) {
	processes, err := getProcesses()
	if err != nil {
		return nil, err
	}

	var matched []Process
	for _, proc := range processes {
		if strings.Contains(strings.ToLower(proc.Name), strings.ToLower(name)) ||
			strings.Contains(strings.ToLower(proc.Command), strings.ToLower(name)) {
			matched = append(matched, proc)
		}
	}

	if len(matched) == 0 {
		return nil, fmt.Errorf("no process found matching %s", name)
	}

	return matched, nil
}
