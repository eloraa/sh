package models

import (
	"fmt"
	"time"

	"portfolio/github"
	"portfolio/styles"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/paginator"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
)

type projectItem struct {
	repo github.Repository
}

func (i projectItem) Title() string { return i.repo.Name }
func (i projectItem) Description() string {
	if i.repo.Description == "" {
		return "No description"
	}
	return i.repo.Description
}
func (i projectItem) FilterValue() string { return i.repo.Name }

type ProjectsModel struct {
	list            list.Model
	viewport        viewport.Model
	loadingViewport viewport.Model
	spinner         spinner.Model
	width           int
	height          int
	githubClient    *github.Client
	readme          string
	loadingReadme   bool
	loadingRepos    bool
	selectedRepo    *github.Repository
	ready           bool
	cachedRepos     []github.Repository
	cacheTime       time.Time
	readmeCache     map[string]readmeCacheEntry
	err             error
	FocusDetail     bool
	highlightColors []string
	delegate        list.DefaultDelegate
	accentColor     string
}

type readmeCacheEntry struct {
	content   string
	timestamp time.Time
}

type reposLoadedMsg []github.Repository
type readmeLoadedMsg string
type errorMsg struct{ err error }

func NewProjectsModel(client *github.Client) ProjectsModel {
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.
		Background(lipgloss.Color(styles.HighlightColors[0])).
		Foreground(lipgloss.Color("0")).
		BorderLeft(false).
		PaddingLeft(2)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.
		Foreground(lipgloss.Color("243")).
		BorderLeft(false).
		PaddingLeft(2)
	delegate.Styles.NormalTitle = delegate.Styles.NormalTitle.
		BorderLeft(false).
		PaddingLeft(2)
	delegate.Styles.NormalDesc = delegate.Styles.NormalDesc.
		BorderLeft(false).
		PaddingLeft(2)
	delegate.Styles.DimmedTitle = delegate.Styles.DimmedTitle.
		BorderLeft(false).
		PaddingLeft(2)
	delegate.Styles.DimmedDesc = delegate.Styles.DimmedDesc.
		BorderLeft(false).
		PaddingLeft(2)

	l := list.New([]list.Item{}, delegate, 0, 0)
	l.Title = "Projects"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.Styles.Title = lipgloss.NewStyle().
		Foreground(lipgloss.Color("243"))

	l.Paginator.Type = paginator.Arabic
	l.Paginator.ArabicFormat = "%d/%d"

	s := spinner.New()
	s.Spinner = spinner.Globe
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("63"))

	return ProjectsModel{
		list:            l,
		githubClient:    client,
		spinner:         s,
		loadingRepos:    true,
		readmeCache:     make(map[string]readmeCacheEntry),
		highlightColors: styles.HighlightColors,
		delegate:        delegate,
		accentColor:     styles.GetRandomColor(),
	}
}

func (m ProjectsModel) Init() tea.Cmd {
	if m.isCacheValid() {
		return func() tea.Msg {
			return reposLoadedMsg(m.cachedRepos)
		}
	}
	return tea.Batch(m.spinner.Tick, m.loadRepos())
}

func (m ProjectsModel) isCacheValid() bool {
	return len(m.cachedRepos) > 0 && time.Since(m.cacheTime) < time.Hour
}

func (m ProjectsModel) loadRepos() tea.Cmd {
	return func() tea.Msg {
		repos, err := m.githubClient.GetPublicRepos()
		if err != nil {
			return errorMsg{err}
		}
		return reposLoadedMsg(repos)
	}
}

func (m ProjectsModel) loadReadme(repoName string) tea.Cmd {
	if cached, ok := m.readmeCache[repoName]; ok {
		if time.Since(cached.timestamp) < time.Hour {
			return func() tea.Msg {
				return readmeLoadedMsg(cached.content)
			}
		}
	}

	return func() tea.Msg {
		readme, err := m.githubClient.GetReadme(repoName)
		if err != nil {
			return readmeLoadedMsg("Failed to load README")
		}
		return readmeLoadedMsg(readme)
	}
}

func (m ProjectsModel) Update(msg tea.Msg) (ProjectsModel, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		var listWidth, detailWidth int
		if m.width < 80 {
			listWidth = m.width
			detailWidth = m.width
		} else {
			listWidth = int(float64(m.width) * 0.4)
			detailWidth = m.width - listWidth - 1
		}

		m.list.SetSize(listWidth-4, m.height)

		if !m.ready {
			m.viewport = viewport.New(detailWidth-8, m.height)
			m.viewport.YPosition = 0
			m.loadingViewport = viewport.New(detailWidth-1, m.height)
			m.loadingViewport.YPosition = 0
			m.ready = true
		} else {
			m.viewport.Width = detailWidth - 8
			m.viewport.Height = m.height
			m.loadingViewport.Width = detailWidth - 1
			m.loadingViewport.Height = m.height
		}

		if m.selectedRepo != nil {
			if m.loadingReadme {
				spinnerText := m.spinner.View() + " Loading README..."
				verticalPadding := (m.height - 1) / 2
				paddedContent := ""
				for i := 0; i < verticalPadding; i++ {
					paddedContent += "\n"
				}
				paddedContent += spinnerText
				centeredContent := lipgloss.Place(detailWidth-1, m.height, lipgloss.Center, lipgloss.Top, paddedContent)
				m.loadingViewport.SetContent(centeredContent)
			} else {
				m.viewport.SetContent(m.getDetailContent(detailWidth))
			}
		}

	case reposLoadedMsg:
		m.loadingRepos = false

		if len(msg) > 0 {
			m.cachedRepos = msg
			m.cacheTime = time.Now()
		}

		items := make([]list.Item, len(msg))
		for i, repo := range msg {
			items[i] = projectItem{repo: repo}
		}
		m.list.SetItems(items)

	case errorMsg:
		m.loadingRepos = false
		m.loadingReadme = false
		m.err = msg.err

	case spinner.TickMsg:
		var spinnerCmd tea.Cmd
		m.spinner, spinnerCmd = m.spinner.Update(msg)
		if m.loadingRepos || m.loadingReadme {
			return m, spinnerCmd
		}

	case readmeLoadedMsg:
		m.readme = string(msg)
		m.loadingReadme = false

		if m.selectedRepo != nil {
			m.readmeCache[m.selectedRepo.Name] = readmeCacheEntry{
				content:   string(msg),
				timestamp: time.Now(),
			}
		}

		if m.ready && m.selectedRepo != nil {
			detailWidth := m.width - int(float64(m.width)*0.4) - 1
			m.viewport.SetContent(m.getDetailContent(detailWidth))
			m.viewport.GotoTop()
		}

	case tea.MouseMsg:
		if m.FocusDetail {
			if m.ready && !m.loadingReadme {
				m.viewport, cmd = m.viewport.Update(msg)
				return m, cmd
			}
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if m.FocusDetail {
				return m, nil
			}
			if item, ok := m.list.SelectedItem().(projectItem); ok {
				m.selectedRepo = &item.repo
				m.FocusDetail = true
				m.loadingReadme = true
				m.readme = ""
				m.accentColor = styles.GetRandomColor()
				if m.ready {
					detailWidth := m.width - int(float64(m.width)*0.4) - 1
					spinnerText := m.spinner.View() + " Loading README..."
					verticalPadding := (m.height - 1) / 2
					paddedContent := ""
					for i := 0; i < verticalPadding; i++ {
						paddedContent += "\n"
					}
					paddedContent += spinnerText
					centeredContent := lipgloss.Place(detailWidth-1, m.height, lipgloss.Center, lipgloss.Top, paddedContent)
					m.loadingViewport.SetContent(centeredContent)
					m.viewport.GotoTop()
				}
				return m, tea.Batch(m.spinner.Tick, m.loadReadme(item.repo.Name))
			}
		case "esc":
			if m.FocusDetail {
				m.FocusDetail = false
				m.selectedRepo = nil
				m.readme = ""
				m.accentColor = styles.GetRandomColor()
				return m, nil
			}
		default:
			if m.FocusDetail {
				if m.ready && !m.loadingReadme {
					m.viewport, cmd = m.viewport.Update(msg)
					cmds = append(cmds, cmd)
				}
			}
		}
	}

	if !m.FocusDetail {
		prevIndex := m.list.Index()
		m.list, cmd = m.list.Update(msg)
		cmds = append(cmds, cmd)

		if m.list.Index() != prevIndex {
			m.delegate.Styles.SelectedTitle = m.delegate.Styles.SelectedTitle.
				Background(lipgloss.Color(styles.GetRandomColor()))
			m.list.SetDelegate(m.delegate)
		}
	}

	return m, tea.Batch(cmds...)
}

func (m ProjectsModel) View() string {
	if m.width == 0 {
		return "Loading projects..."
	}

	if m.err != nil {
		errorText := lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Render("Error loading projects: " + m.err.Error())
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, errorText)
	}

	if m.loadingRepos {
		spinnerText := m.spinner.View() + " Loading projects..."
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, spinnerText)
	}

	isSmallScreen := m.width < 80

	if isSmallScreen {
		if m.FocusDetail && m.selectedRepo != nil {
			if m.loadingReadme {
				spinnerText := "   " + m.spinner.View() + " Loading README..."
				return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, spinnerText)
			} else {
				return m.viewport.View()
			}
		} else {
			return m.list.View()
		}
	}

	listWidth := int(float64(m.width) * 0.4)
	listStyle := lipgloss.NewStyle().
		Width(listWidth).
		Height(m.height)

	detailWidth := m.width - listWidth - 1
	var detailContent string

	borderColor := lipgloss.Color("240")
	if m.FocusDetail && m.selectedRepo != nil && !m.loadingReadme {
		borderColor = lipgloss.Color(m.accentColor)
	}

	if m.selectedRepo == nil {
		emptyText := lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Render("Press Enter to view project details")
		centeredContent := lipgloss.Place(detailWidth-1, m.height, lipgloss.Center, lipgloss.Center, emptyText)
		detailContent = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderLeft(true).
			BorderForeground(borderColor).
			Width(detailWidth).
			Height(m.height).
			Render(centeredContent)
	} else if m.loadingReadme {
		detailContent = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderLeft(true).
			BorderForeground(borderColor).
			Width(detailWidth).
			Height(m.height).
			Render(m.loadingViewport.View())
	} else {
		detailContent = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderLeft(true).
			BorderForeground(borderColor).
			Width(detailWidth).
			Height(m.height).
			Render(m.viewport.View())
	}

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		listStyle.Render(m.list.View()),
		detailContent,
	)
}

func (m ProjectsModel) getDetailContent(width int) string {
	if m.selectedRepo == nil {
		return ""
	}

	repo := m.selectedRepo

	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(m.accentColor)).
		Bold(true).
		Padding(0, 0, 1, 0)

	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Width(12)

	valueStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("255"))

	readmeTitle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("15")).
		Padding(1, 0, 1, 4).
		Render("README")

	var readmeContent string
	if m.loadingReadme {
		readmeContent = "Loading README..."
	} else if m.readme == "" {
		readmeContent = "No README available"
	} else {
		codeColor := styles.GetRandomColor()
		customStyle := fmt.Sprintf(`{
			"document": {
				"margin": 0
			},
			"heading": {
				"color": "%s",
				"bold": true
			},
			"h1": {
				"color": "%s",
				"bold": true,
				"suffix": "\n"
			},
			"h2": {
				"color": "%s",
				"suffix": "\n"
			},
			"h3": {
				"color": "%s",
				"suffix": "\n"
			},
			"h4": {
				"color": "%s",
				"suffix": "\n"
			},
			"h5": {
				"color": "%s",
				"suffix": "\n"
			},
			"h6": {
				"color": "%s",
				"suffix": "\n"
			},
			"code": {
				"color": "%s"
			},
			"code_block": {
				"block_prefix": "\n",
    			"theme": "solarized-dark",
				"background_color": "235"
			},
			"list": {
				"block_suffix": "\n",
				"level_indent": 3
			},
			"item": {
				"block_prefix": "• "
			},
			"enumeration": {
				"block_prefix": ". "
			}
		}`, m.accentColor, m.accentColor, "7", "250", "250", "250", "250", codeColor)

		renderer, err := glamour.NewTermRenderer(
			glamour.WithStylesFromJSONBytes([]byte(customStyle)),
			glamour.WithWordWrap(width-8),
		)
		if err != nil {
			readmeContent = m.readme
		} else {
			rendered, err := renderer.Render(m.readme)
			if err != nil {
				readmeContent = m.readme
			} else {
				readmeContent = rendered
			}
		}
	}

	pad := "    "

	paddedReadme := ""
	if readmeContent != "" {
		lines := lipgloss.NewStyle().PaddingLeft(4).Render(readmeContent)
		paddedReadme = lines
	}

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		"",
		"",
		pad+titleStyle.Render(repo.Name),
		pad+lipgloss.JoinHorizontal(
			lipgloss.Left,
			labelStyle.Render("Language:"),
			valueStyle.Render(getLanguageOrNA(repo.Language)),
		),
		pad+lipgloss.JoinHorizontal(
			lipgloss.Left,
			labelStyle.Render("Stars:"),
			valueStyle.Render(fmt.Sprintf("%d", repo.Stars)),
		),
		pad+lipgloss.JoinHorizontal(
			lipgloss.Left,
			labelStyle.Render("Forks:"),
			valueStyle.Render(fmt.Sprintf("%d", repo.Forks)),
		),
		pad+labelStyle.Render("URL:"),
		pad+makeClickableURL(repo.HTMLURL),
		"",
		pad+readmeTitle,
		"",
		paddedReadme,
	)

	return content
}

func getLanguageOrNA(lang string) string {
	if lang == "" {
		return "N/A"
	}
	return lang
}

func makeClickableURL(url string) string {
	return fmt.Sprintf("\033]8;;%s\033\\%s\033]8;;\033\\", url, url)
}
