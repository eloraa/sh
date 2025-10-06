package main

import (
	"fmt"
	"os"

	"portfolio/github"
	"portfolio/models"
	"portfolio/styles"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type page int

const (
	homePage page = iota
	projectsPage
	aboutPage
)

type Model struct {
	page          page
	width         int
	height        int
	githubClient  *github.Client
	homeModel     models.HomeModel
	projectsModel models.ProjectsModel
	aboutModel    models.AboutModel
	accentColor   string
}

func initialModel() Model {
	client := github.NewClient("eloraa")
	return Model{
		page:          homePage,
		githubClient:  client,
		homeModel:     models.NewHomeModel(),
		projectsModel: models.NewProjectsModel(client),
		aboutModel:    models.NewAboutModel(),
		accentColor:   styles.GetRandomColor(),
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		tea.EnterAltScreen,
		m.homeModel.Init(),
		m.projectsModel.Init(),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "h":
			if m.page != homePage {
				m.page = homePage
				m.accentColor = styles.GetRandomColor()
			}
			return m, nil
		case "p":
			if m.page != projectsPage {
				m.page = projectsPage
				m.accentColor = styles.GetRandomColor()
			}
			return m, nil
		case "a":
			if m.page != aboutPage {
				m.page = aboutPage
				m.accentColor = styles.GetRandomColor()
			}
			return m, nil
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		nav := m.renderNav()
		help := m.renderHelp()
		navHeight := lipgloss.Height(nav)
		helpHeight := lipgloss.Height(help)
		contentHeight := m.height - navHeight - helpHeight

		adjustedMsg := tea.WindowSizeMsg{
			Width:  msg.Width,
			Height: contentHeight,
		}

		m.homeModel, cmd = m.homeModel.Update(adjustedMsg)
		cmds = append(cmds, cmd)
		m.projectsModel, cmd = m.projectsModel.Update(adjustedMsg)
		cmds = append(cmds, cmd)
		m.aboutModel, cmd = m.aboutModel.Update(adjustedMsg)
		cmds = append(cmds, cmd)
		return m, tea.Batch(cmds...)
	}

	switch m.page {
	case homePage:
		m.homeModel, cmd = m.homeModel.Update(msg)
		var projectsCmd tea.Cmd
		m.projectsModel, projectsCmd = m.projectsModel.Update(msg)
		return m, tea.Batch(cmd, projectsCmd)
	case projectsPage:
		m.projectsModel, cmd = m.projectsModel.Update(msg)
		var homeCmd tea.Cmd
		m.homeModel, homeCmd = m.homeModel.Update(msg)
		return m, tea.Batch(cmd, homeCmd)
	case aboutPage:
		m.aboutModel, cmd = m.aboutModel.Update(msg)
		var projectsCmd tea.Cmd
		m.projectsModel, projectsCmd = m.projectsModel.Update(msg)
		var homeCmd tea.Cmd
		m.homeModel, homeCmd = m.homeModel.Update(msg)
		return m, tea.Batch(cmd, projectsCmd, homeCmd)
	}

	return m, cmd
}

func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	nav := m.renderNav()

	help := m.renderHelp()

	navHeight := lipgloss.Height(nav)
	helpHeight := lipgloss.Height(help)
	contentHeight := m.height - navHeight - helpHeight

	var content string
	switch m.page {
	case homePage:
		content = m.homeModel.View()
	case projectsPage:
		content = m.projectsModel.View()
	case aboutPage:
		content = m.aboutModel.View()
	}

	contentStyle := lipgloss.NewStyle().
		MaxHeight(contentHeight).
		Width(m.width)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		nav,
		contentStyle.Render(content),
		help,
	)
}

func (m Model) renderNav() string {
	activeKeyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("255"))
	inactiveKeyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

	activePageStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(m.accentColor))
	inactivePageStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

	activeTab := lipgloss.NewStyle().Padding(0, 2)
	inactiveTab := lipgloss.NewStyle().Padding(0, 2)

	tabs := []string{}

	if m.page == homePage {
		tabs = append(tabs, activeTab.Render(activeKeyStyle.Render("h ")+activePageStyle.Render("home")))
	} else {
		tabs = append(tabs, inactiveTab.Render(inactiveKeyStyle.Render("h ")+inactivePageStyle.Render("home")))
	}

	if m.page == projectsPage {
		tabs = append(tabs, activeTab.Render(activeKeyStyle.Render("p ")+activePageStyle.Render("projects")))
	} else {
		tabs = append(tabs, inactiveTab.Render(inactiveKeyStyle.Render("p ")+inactivePageStyle.Render("projects")))
	}

	if m.page == aboutPage {
		tabs = append(tabs, activeTab.Render(activeKeyStyle.Render("a ")+activePageStyle.Render("about")))
	} else {
		tabs = append(tabs, inactiveTab.Render(inactiveKeyStyle.Render("a ")+inactivePageStyle.Render("about")))
	}

	navBar := lipgloss.JoinHorizontal(lipgloss.Top, tabs...)

	return lipgloss.NewStyle().
		Width(m.width).
		Align(lipgloss.Center).
		Padding(1, 0).
		Render(navBar)
}

func (m Model) renderHelp() string {
	infoStyle := lipgloss.NewStyle().
		Width(m.width).
		Align(lipgloss.Center).
		Foreground(lipgloss.Color("240"))

	var infoText string
	switch m.page {
	case homePage:
		infoText = "Navigate through pages to explore my work"
	case projectsPage:
		if m.projectsModel.FocusDetail {
			infoText = "Press ESC to return to project list"
		} else {
			infoText = "Scroll through project details with arrow keys"
		}
	case aboutPage:
		infoText = "Learn more about my skills and experience"
	}

	info := infoStyle.Render(infoText)

	separatorLine := ""
	for i := 0; i < m.width-4; i++ {
		separatorLine += "─"
	}
	separator := lipgloss.NewStyle().
		Width(m.width).
		Align(lipgloss.Center).
		Foreground(lipgloss.Color("240")).
		Render(separatorLine)

	keyStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("255"))

	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240"))

	var keyItems []string
	switch m.page {
	case projectsPage:
		if m.projectsModel.FocusDetail {
			keyItems = []string{
				keyStyle.Render("esc ") + labelStyle.Render("back"),
				keyStyle.Render("↑/↓ ") + labelStyle.Render("scroll"),
				keyStyle.Render("q ") + labelStyle.Render("quit"),
			}
		} else {
			keyItems = []string{
				keyStyle.Render("h ") + labelStyle.Render("home"),
				keyStyle.Render("↑/↓ ") + labelStyle.Render("navigate"),
				keyStyle.Render("q ") + labelStyle.Render("quit"),
				keyStyle.Render("enter ") + labelStyle.Render("select"),
				keyStyle.Render("a ") + labelStyle.Render("about"),
			}
		}
	default:
		keyItems = []string{
			keyStyle.Render("h ") + labelStyle.Render("home"),
			keyStyle.Render("p ") + labelStyle.Render("projects"),
			keyStyle.Render("a ") + labelStyle.Render("about"),
			keyStyle.Render("q ") + labelStyle.Render("quit"),
		}
	}

	spacing := "    "
	finalKeyBindings := ""
	for i, item := range keyItems {
		finalKeyBindings += item
		if i < len(keyItems)-1 {
			finalKeyBindings += spacing
		}
	}

	keysBar := lipgloss.NewStyle().
		Width(m.width).
		Align(lipgloss.Center).
		Render(finalKeyBindings)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		"",
		info,
		"",
		separator,
		"",
		keysBar,
	)
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(1)
	}
}
