# PortManager

A terminal user interface (TUI) tool built with bubbletea to monitor processes and their network ports on macOS/Linux.

## Features

- **Display all processes with their network ports**: Shows running processes and the ports they're listening on
- **Filter by port**: Pass a port number to see which process is occupying it
- **Filter by process name**: Pass a process name to see which ports it's using
- **Interactive search**: Press `/` to search by PID, name, port, or command in real-time
- **Kill process by port**: Directly kill a process occupying a specific port
- **Kill from TUI**: Press 'x' to kill the selected process directly from the interface
- **Interactive TUI**: Navigate through processes with keyboard controls

## Installation

```bash
go mod tidy
go build -o portmanager
```

## Usage

### Show all processes and ports
```bash
./portmanager
```

### Show process occupying a specific port
```bash
./portmanager -p 8080
# or
./portmanager --port 8080
```

### Show ports used by a specific process
```bash
./portmanager -n node
# or
./portmanager --name chrome
```

### Kill process on a specific port
```bash
./portmanager -k 8080
# or
./portmanager --kill 8080
```

### Combine filters
```bash
./portmanager -p 8080 -n node
```

## TUI Controls

- **/** - Enter search mode (filter by PID, name, port, or command)
- **↑/k** - Move cursor up
- **↓/j** - Move cursor down
- **Enter** - Select process / Confirm search
- **x** - Kill selected process
- **Escape** - Cancel search
- **q** - Quit

## Requirements

- macOS or Linux
- `lsof` command must be available

## How It Works

PortManager uses the `lsof` command to:
1. List all open network connections
2. Extract process information (PID, name, command)
3. Identify which ports each process is using
4. Display the information in an interactive TUI

The tool automatically refreshes every 2 seconds to show real-time changes.
