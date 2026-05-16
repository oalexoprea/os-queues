# OS Queues Sim

A simple terminal user interface (TUI) application written in Go that simulates and visualizes how operating system queues (Ready Queue, Wait Queue, and Message Queue) function.

It uses [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lipgloss](https://github.com/charmbracelet/lipgloss) from Charm to render a `top`-like live monitoring dashboard.

## Features

*   **Live Simulation:** Background goroutines act as the OS scheduler, device I/O controllers, and inter-process communicators.
*   **Visual Dashboards:** Animated progress bars showing queue capacity (Ready/CPU, Wait/IO, and IPC).
*   **Event Logging:** Real-time log of process state transitions (e.g., executing, waiting for I/O, preempted).

## Running

1. Ensure you have Go installed.
2. Run the program:
   ```bash
   cd os-queues-sim
   go run main.go
   ```
3. Press `q` or `ctrl+c` to exit the application.
