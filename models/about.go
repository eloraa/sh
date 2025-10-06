package models

import (
	"portfolio/styles"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type AboutModel struct {
	viewport viewport.Model
	width    int
	height   int
	ready    bool
}

func NewAboutModel() AboutModel {
	return AboutModel{}
}

func (m AboutModel) Init() tea.Cmd {
	return nil
}

func (m AboutModel) Update(msg tea.Msg) (AboutModel, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		viewportWidth := msg.Width
		viewportHeight := msg.Height

		if !m.ready {
			m.viewport = viewport.New(viewportWidth, viewportHeight)
			m.viewport.SetContent(m.getContent())
			m.ready = true
		} else {
			m.viewport.Width = viewportWidth
			m.viewport.Height = viewportHeight
			m.viewport.SetContent(m.getContent())
		}
		return m, nil
	}

	if m.ready {
		m.viewport, cmd = m.viewport.Update(msg)
	}

	return m, cmd
}

func (m AboutModel) View() string {
	if !m.ready {
		return "Loading..."
	}

	return m.viewport.View()
}

func (m AboutModel) getContent() string {
	sectionStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("255")).
		Width(m.width)

	extensions := []string{".html", ".css", ".js", ".scss", ".xd", ".fig", ".ts", ".tsx", ".cpp", ".go", ".lua", ".glsl"}
	var coloredExts string
	for i, ext := range extensions {
		extStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(styles.GetRandomColor()))
		coloredExts += extStyle.Render(ext)
		if i < len(extensions)-1 {
			coloredExts += ", "
		}
	}

	emailStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(styles.GetRandomColor()))

	separatorStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Width(m.width)

	// Create separator based on width
	separator := ""
	sepWidth := m.width
	if sepWidth > 60 {
		sepWidth = 60
	}
	for i := 0; i < sepWidth; i++ {
		separator += "─"
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		"",
		"",
		sectionStyle.Render(" My name is Neon and I'm a UI and Frontend Web Developer."),
		"",
		separatorStyle.Render(separator),
		"",
		sectionStyle.Render("⚙️  I use daily: "+coloredExts),
		"",
		sectionStyle.Render("💬 Ping me about UI Design / Web Design / Development / Shaders / WEBGL"),
		"",
		sectionStyle.Render("📫 Reach me: "+emailStyle.Render("me@aruu.me")),
		"",
	)
}
