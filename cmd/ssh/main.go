package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"portfolio/github"
	"portfolio/models"
	"portfolio/styles"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/log"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/activeterm"
	"github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
)

const (
	host = "localhost"
	port = "23234"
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

func main() {
	s, err := wish.NewServer(
		wish.WithAddress(fmt.Sprintf("%s:%s", host, port)),
		wish.WithHostKeyPath(".ssh/id_ed25519"),
		wish.WithMiddleware(
			bubbletea.Middleware(teaHandler),
			activeterm.Middleware(),
			logging.Middleware(),
		),
	)
	if err != nil {
		log.Error("Could not start server", "error", err)
		os.Exit(1)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	log.Info("Starting SSH server", "host", host, "port", port)
	go func() {
		if err = s.ListenAndServe(); err != nil {
			log.Error("Could not start server", "error", err)
			done <- nil
		}
	}()

	<-done
	log.Info("Stopping SSH server")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer func() { cancel() }()
	if err := s.Shutdown(ctx); err != nil {
		log.Error("Could not stop server", "error", err)
	}
}

func teaHandler(s ssh.Session) (tea.Model, []tea.ProgramOption) {
	_, _, active := s.Pty()
	if !active {
		wish.Fatalln(s, "no active terminal, skipping")
		return nil, nil
	}

	client := github.NewClient("eloraa")
	m := Model{
		page:          homePage,
		githubClient:  client,
		homeModel:     models.NewHomeModel(),
		projectsModel: models.NewProjectsModel(client),
		aboutModel:    models.NewAboutModel(),
		accentColor:   styles.GetRandomColor(),
	}

	return m, []tea.ProgramOption{
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
		tea.WithOutput(s),
		tea.WithInput(s),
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

	var content string
	switch m.page {
	case homePage:
		content = m.homeModel.View()
	case projectsPage:
		content = m.projectsModel.View()
	case aboutPage:
		content = m.aboutModel.View()
	}

	navHeight := lipgloss.Height(nav)
	helpHeight := lipgloss.Height(help)
	contentHeight := m.height - navHeight - helpHeight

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

	centeredNav := lipgloss.Place(
		m.width,
		lipgloss.Height(navBar),
		lipgloss.Center,
		lipgloss.Top,
		navBar,
	)

	return centeredNav
}

func (m Model) renderHelp() string {
	helpText := "h home     ↑/↓ navigate     q quit     enter select     a about"

	if m.page == projectsPage && m.projectsModel.FocusDetail {
		helpText = "Press ESC to return to project list"
	}

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Width(m.width).
		Align(lipgloss.Center)

	separator := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Width(m.width).
		Render("─")

	return lipgloss.JoinVertical(
		lipgloss.Center,
		separator,
		helpStyle.Render(helpText),
	)
}
