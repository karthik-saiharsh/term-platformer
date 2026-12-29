package main

import (
	"image/color"
	"math/rand/v2"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// ////////////////// Types & Constants ////////////////////
type Point struct {
	X int
	Y int
}

type Model struct {
	Width     int
	Height    int
	Player    Point
	U         float64
	Direction string
	Enemies   map[Point]struct{}
	GameOver  bool
}

type tickMsg time.Time

const frameDuration time.Duration = time.Second / 24 // 24fps
const g float64 = 0.4

// ////////////////// Game Styling ////////////////////
var (
	bgColor     = lipgloss.Color("#501904")
	textColor   = lipgloss.Color("#f0e8dd")
	borderColor = lipgloss.Color("#752b0b")

	mainWindow = lipgloss.NewStyle().
			Background(bgColor).
			Foreground(textColor).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderColor).
			AlignHorizontal(lipgloss.Center).
			AlignVertical(lipgloss.Center)
)

// ////////////////// Bubble Tea Model Implementation ////////////////////
func (m Model) Init() tea.Cmd {
	return tick()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "left", "right":
			m.Direction = msg.String()
		}

	case tea.KeyReleaseMsg:
		if msg.String() == m.Direction {
			m.Direction = ""
		}

		if msg.String() == "space" || msg.String() == "up" {
			// Jump
			m.Player.Y -= 5
			m.U = 0
		}

	case tickMsg:

		if m.GameOver {
			return m, nil
		}

		// Check for collisions
		if m.checkCollision() {
			m.GameOver = true
			return m, tick()
		}

		switch m.Direction {
		case "left":
			m.Player.X -= 2
		case "right":
			m.Player.X += 2
		}

		// Simulate Gravity
		if m.Player.Y < m.getGroundY() {
			m.U += g
			m.Player.Y += int(m.U)
		}

		if m.Player.X > m.Width/2 {
			m.Player.X = 0
		}

		if m.Player.X < 0 {
			m.Player.X = m.Width / 2
		}

		if m.Player.Y > m.getGroundY() {
			m.Player.Y = m.getGroundY()
			m.U = 0
		}

		if m.Player.Y < 0 {
			m.Player.Y = 0
		}

		// Randomly Generate Enemies
		enemy := rand.IntN(101)
		if enemy >= 95 {
			// Have an 20% chance of spawning an enemy block
			newEnemy := Point{X: m.Width/2 - 1, Y: m.getGroundY()}
			m.Enemies[newEnemy] = struct{}{}
		}

		m.moveEnemies()
		m.clearBadEnemies()

		return m, tick()

	case tea.WindowSizeMsg:
		m.updateDim(msg.Width, msg.Height)

	}
	return m, nil
}

func (m Model) View() tea.View {
	if m.Width == 0 || m.Height == 0 {
		return tea.NewView("")
	}

	if m.GameOver {
		return tea.NewView(mainWindow.Render("Game Over"))
	}

	view := tea.NewView(mainWindow.Render(m.renderBoard()))
	view.AltScreen = true
	view.KeyboardEnhancements.ReportEventTypes = true
	return view
}

// ////////////////// Main Function ////////////////////
func main() {
	p := tea.NewProgram(Model{
		Enemies:  make(map[Point]struct{}),
		GameOver: false,
	})

	if _, err := p.Run(); err != nil {
		panic(err)
	}
}

// ////////////////// Helper Functions ////////////////////
func (m *Model) updateDim(width, height int) {
	m.Width = width - 2
	m.Height = height - 3
	mainWindow = mainWindow.Width(m.Width).Height(m.Height)

	// Set the Player to be in the center of the screen
	x := m.Width / 4 // Since each cell is 2 spaces
	y := m.getGroundY()

	m.Player = Point{X: x, Y: y}
}

func renderCell(c color.Color) string {
	return lipgloss.NewStyle().Background(c).Render("  ")
}

func (m *Model) renderBoard() string {

	var board strings.Builder

	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width/2; /* 2 spaces per cell*/ x++ {

			if x == m.Player.X && y == m.Player.Y {
				board.WriteString(renderCell(textColor))
			} else {

				// Draw enemy blocks
				p := Point{X: x, Y: y}
				if _, exists := m.Enemies[p]; exists {
					board.WriteString(renderCell(borderColor))
				}

				if y == m.Height/2+m.Height/4 || y == m.Height/2+m.Height/4+1 {
					board.WriteString(renderCell(borderColor))
				} else {
					board.WriteString(renderCell(bgColor))
				}
			}
		}
		board.WriteString("\n")
	}

	return board.String()
}

func tick() tea.Cmd {
	return tea.Tick(frameDuration, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m *Model) getGroundY() int {
	return m.Height/2 + m.Height/4 - 1
}

func (m *Model) moveEnemies() {
	for enemy, _ := range m.Enemies {
		delete(m.Enemies, enemy)

		enemy.X--

		m.Enemies[enemy] = struct{}{}
	}
}

func (m *Model) clearBadEnemies() {
	// Clear enemies that moved out of the game screen
	for enemy, _ := range m.Enemies {
		if enemy.X <= 0 {
			delete(m.Enemies, enemy)
		}
	}
}

func (m *Model) checkCollision() bool {
	player := m.Player

	_, exists := m.Enemies[player]

	return exists
}
