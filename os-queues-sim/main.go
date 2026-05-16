package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Process represents a simulated process
type Process struct {
	ID    int
	State string
}

// Global queues
var (
	readyQueue   = make(chan Process, 15)
	waitQueue    = make(chan Process, 15)
	messageQueue = make(chan string, 10)
	logChan      = make(chan string, 100)
)

// UI Styles
var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FAFAFA")).Background(lipgloss.Color("#7D56F4")).Padding(0, 1).MarginBottom(1)
	queueStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1).MarginRight(2).Width(28)
	readyColor = lipgloss.Color("#04B575")
	waitColor  = lipgloss.Color("#FF71CE")
	msgColor   = lipgloss.Color("#01CDFE")
	logStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#A0A0A0"))
)

// Messages for Bubble Tea
type tickMsg time.Time
type logMsg string

// TUI Model
type model struct {
	logs []string
}

func initialModel() model {
	return model{
		logs: make([]string, 0),
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(),
		waitForLog(),
	)
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Millisecond*100, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func waitForLog() tea.Cmd {
	return func() tea.Msg {
		return logMsg(<-logChan)
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case tickMsg:
		return m, tickCmd()
	case logMsg:
		m.logs = append(m.logs, string(msg))
		if len(m.logs) > 50 {
			m.logs = m.logs[1:] // Keep buffer size manageable
		}
		return m, waitForLog()
	}
	return m, nil
}

func (m model) View() string {
	s := titleStyle.Render("OS Queues Monitor") + "\n\n"

	// Render the three main queues side by side
	readyView := renderQueue("Ready Queue (CPU)", len(readyQueue), cap(readyQueue), readyColor)
	waitView := renderQueue("Wait Queue (I/O)", len(waitQueue), cap(waitQueue), waitColor)
	msgView := renderQueue("Message Queue (IPC)", len(messageQueue), cap(messageQueue), msgColor)

	queues := lipgloss.JoinHorizontal(lipgloss.Top, readyView, waitView, msgView)
	s += queues + "\n\n"

	s += lipgloss.NewStyle().Bold(true).Render("Recent Activity Log:") + "\n"

	// Print last 12 logs
	start := 0
	if len(m.logs) > 12 {
		start = len(m.logs) - 12
	}
	for _, l := range m.logs[start:] {
		s += logStyle.Render(l) + "\n"
	}

	// Add empty lines to keep height stable
	for i := 0; i < 12-(len(m.logs)-start); i++ {
		s += "\n"
	}

	s += "\nPress 'q' or 'ctrl+c' to quit.\n"
	return s
}

func renderQueue(name string, length, capacity int, color lipgloss.Color) string {
	pct := float64(length) / float64(capacity)
	bars := int(pct * 20) // 20 characters wide bar
	if bars == 0 && length > 0 {
		bars = 1 // Ensure at least 1 bar if not empty
	}
	
	barStr := strings.Repeat("█", bars) + strings.Repeat("░", 20-bars)

	content := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.NewStyle().Bold(true).Foreground(color).Render(name),
		fmt.Sprintf("Capacity: %d / %d", length, capacity),
		lipgloss.NewStyle().Foreground(color).Render(barStr),
	)

	return queueStyle.BorderForeground(color).Render(content)
}

func main() {
	// Start simulation
	go simulateCPU()
	go simulateIPC()

	// Add initial processes
	logChan <- "[System] Loading initial processes into memory..."
	for i := 1; i <= 6; i++ {
		readyQueue <- Process{ID: i, State: "Ready"}
	}

	// Start TUI
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error starting TUI: %v", err)
	}
}

// simulateCPU acts as both the scheduler and I/O device controller
func simulateCPU() {
	for {
		select {
		case p := <-readyQueue:
			logChan <- fmt.Sprintf("[CPU] Executing Process %d...", p.ID)
			time.Sleep(time.Millisecond * time.Duration(400+rand.Intn(400)))

			action := rand.Intn(4)
			switch action {
			case 0, 1:
				logChan <- fmt.Sprintf("  -> Process %d needs I/O. Moved to Wait Queue.", p.ID)
				p.State = "Waiting"
				select {
				case waitQueue <- p:
				default:
					logChan <- fmt.Sprintf("  -> [WARN] Wait Queue full. Process %d crashed.", p.ID)
				}
			case 2:
				logChan <- fmt.Sprintf("  -> Process %d time slice expired. Preempted.", p.ID)
				p.State = "Ready"
				select {
				case readyQueue <- p:
				default:
					logChan <- fmt.Sprintf("  -> [WARN] Ready Queue full. Process %d dropped.", p.ID)
				}
			case 3:
				logChan <- fmt.Sprintf("  -> Process %d finished execution. Re-spawning new job.", p.ID)
				time.Sleep(time.Millisecond * 200)
				select {
				case readyQueue <- Process{ID: rand.Intn(100) + 10, State: "Ready"}:
				default:
				}
			}

		case p := <-waitQueue:
			logChan <- fmt.Sprintf("[I/O] Processing data for Process %d...", p.ID)
			time.Sleep(time.Millisecond * time.Duration(600+rand.Intn(800)))
			logChan <- fmt.Sprintf("  -> I/O complete. Process %d returned to Ready Queue.", p.ID)
			p.State = "Ready"
			select {
			case readyQueue <- p:
			default:
				logChan <- fmt.Sprintf("  -> [WARN] Ready Queue full. Process %d lost after I/O.", p.ID)
			}
		}
	}
}

func simulateIPC() {
	for {
		time.Sleep(time.Millisecond * time.Duration(1000+rand.Intn(1500)))
		logChan <- "[IPC] Process A is broadcasting a message..."
		select {
		case messageQueue <- "Data":
			time.Sleep(time.Millisecond * 500)
			<-messageQueue
			logChan <- "[IPC] Process B consumed the message."
		default:
			logChan <- "[IPC] Message Queue is full!"
		}
	}
}
