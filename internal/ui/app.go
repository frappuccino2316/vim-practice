package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"vimpra/internal/lesson"
	"vimpra/internal/motion"
)

type state int

const (
	statePlaying state = iota
	stateSuccess
	stateDone
)

type Model struct {
	lessons    []lesson.Lesson
	idx        int
	cursor     motion.Cursor
	state      state
	gPressed   bool // for gg detection
	fWaiting   bool // waiting for f{char}
	width      int
	height     int
}

func New() Model {
	m := Model{lessons: lesson.Motions}
	m.loadLesson(0)
	return m
}

func (m *Model) loadLesson(idx int) {
	m.idx = idx
	m.cursor = motion.Cursor{Row: m.lessons[idx].StartRow, Col: m.lessons[idx].StartCol}
	m.state = statePlaying
	m.gPressed = false
	m.fWaiting = false
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		if m.state == stateDone {
			if msg.String() == "q" || msg.String() == "ctrl+c" {
				return m, tea.Quit
			}
			return m, nil
		}
		if m.state == stateSuccess {
			next := m.idx + 1
			if next >= len(m.lessons) {
				m.state = stateDone
			} else {
				m.loadLesson(next)
			}
			return m, nil
		}

		// playing
		switch {
		case msg.String() == "ctrl+c":
			return m, tea.Quit

		case m.fWaiting:
			m.fWaiting = false
			runes := []rune(msg.String())
			if len(runes) == 1 {
				m.cursor.FindChar(m.lessons[m.idx].Lines, runes[0])
			}

		case msg.String() == "g" && !m.gPressed:
			m.gPressed = true
			return m, nil

		case msg.String() == "g" && m.gPressed:
			m.gPressed = false
			m.cursor.MoveFileStart()

		case msg.String() == "G":
			m.gPressed = false
			m.cursor.MoveFileEnd(m.lessons[m.idx].Lines)

		case msg.String() == "h":
			m.gPressed = false
			m.cursor.MoveH(m.lessons[m.idx].Lines, -1)

		case msg.String() == "l":
			m.gPressed = false
			m.cursor.MoveH(m.lessons[m.idx].Lines, 1)

		case msg.String() == "j":
			m.gPressed = false
			m.cursor.MoveJ(m.lessons[m.idx].Lines)

		case msg.String() == "k":
			m.gPressed = false
			m.cursor.MoveK(m.lessons[m.idx].Lines)

		case msg.String() == "w":
			m.gPressed = false
			m.cursor.MoveW(m.lessons[m.idx].Lines)

		case msg.String() == "b":
			m.gPressed = false
			m.cursor.MoveB(m.lessons[m.idx].Lines)

		case msg.String() == "e":
			m.gPressed = false
			m.cursor.MoveE(m.lessons[m.idx].Lines)

		case msg.String() == "0":
			m.gPressed = false
			m.cursor.MoveLineStart()

		case msg.String() == "$":
			m.gPressed = false
			m.cursor.MoveLineEnd(m.lessons[m.idx].Lines)

		case msg.String() == "f":
			m.gPressed = false
			m.fWaiting = true
			return m, nil

		default:
			m.gPressed = false
		}

		l := m.lessons[m.idx]
		if m.cursor.Row == l.TargetRow && m.cursor.Col == l.TargetCol {
			m.state = stateSuccess
		}
	}
	return m, nil
}

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	hintStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	successStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("82"))
	targetStyle  = lipgloss.NewStyle().Background(lipgloss.Color("52")).Foreground(lipgloss.Color("196"))
	cursorStyle  = lipgloss.NewStyle().Background(lipgloss.Color("33")).Foreground(lipgloss.Color("15"))
	bothStyle    = lipgloss.NewStyle().Background(lipgloss.Color("214")).Foreground(lipgloss.Color("0"))
	boxStyle     = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("62")).Padding(0, 1)
	progressStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("243"))
)

func (m Model) View() string {
	if m.state == stateDone {
		return successStyle.Render("\n  全レッスン完了！おめでとうございます！\n\n  q で終了") + "\n"
	}

	l := m.lessons[m.idx]
	var sb strings.Builder

	// header
	progress := progressStyle.Render(fmt.Sprintf("[%d/%d]", m.idx+1, len(m.lessons)))
	sb.WriteString(titleStyle.Render("vimpra") + "  " + progress + "\n\n")

	// lesson title
	sb.WriteString(titleStyle.Render(l.Title) + "\n")
	sb.WriteString(hintStyle.Render(l.Hint) + "\n\n")

	// text area
	textLines := renderLines(l.Lines, m.cursor, motion.Cursor{Row: l.TargetRow, Col: l.TargetCol})
	sb.WriteString(boxStyle.Render(strings.Join(textLines, "\n")))
	sb.WriteString("\n\n")

	// status
	if m.state == stateSuccess {
		sb.WriteString(successStyle.Render("  ✓ 正解！任意のキーで次へ") + "\n")
	} else if m.fWaiting {
		sb.WriteString(hintStyle.Render("  f の後に検索する文字を入力...") + "\n")
	} else {
		pos := fmt.Sprintf("  cursor: (%d,%d)  target: (%d,%d)", m.cursor.Row, m.cursor.Col, l.TargetRow, l.TargetCol)
		sb.WriteString(hintStyle.Render(pos) + "\n")
	}

	sb.WriteString(hintStyle.Render("\n  Ctrl+C で終了"))
	return sb.String()
}

func renderLines(lines []string, cur, tgt motion.Cursor) []string {
	result := make([]string, len(lines))
	for row, line := range lines {
		runes := []rune(line)
		var lb strings.Builder
		for col, ch := range runes {
			isCur := cur.Row == row && cur.Col == col
			isTgt := tgt.Row == row && tgt.Col == col
			s := string(ch)
			switch {
			case isCur && isTgt:
				lb.WriteString(bothStyle.Render(s))
			case isCur:
				lb.WriteString(cursorStyle.Render(s))
			case isTgt:
				lb.WriteString(targetStyle.Render(s))
			default:
				lb.WriteString(s)
			}
		}
		if len(runes) == 0 {
			lb.WriteString(" ")
		}
		result[row] = lb.String()
	}
	return result
}
