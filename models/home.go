package models

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"strings"
	"time"

	"portfolio/styles"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type HomeModel struct {
	viewport       viewport.Model
	width          int
	height         int
	ready          bool
	glitchText     string
	baseColor      string
	gradientShift  float64
	words          []string
	currentWord    string
	targetWord     string
	glitchProgress float64
}

type glitchTickMsg time.Time

func NewHomeModel() HomeModel {
	words := loadWords()
	firstWord := ""
	if len(words) > 0 {
		firstWord = words[0]
	}

	return HomeModel{
		glitchText:     firstWord,
		baseColor:      styles.GetRandomColor(),
		gradientShift:  0,
		words:          words,
		currentWord:    firstWord,
		targetWord:     firstWord,
		glitchProgress: 0,
	}
}

func loadWords() []string {
	data, err := os.ReadFile("words.txt")
	if err != nil {
		return []string{"DEVELOPER", "CREATIVE", "BUILDER", "DESIGNER", "ENGINEER"}
	}
	lines := strings.Split(string(data), "\n")
	var words []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			words = append(words, line)
		}
	}
	return words
}

func (m HomeModel) Init() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg {
		return glitchTickMsg(t)
	})
}

func (m HomeModel) Update(msg tea.Msg) (HomeModel, tea.Cmd) {
	switch msg := msg.(type) {
	case glitchTickMsg:
		m.gradientShift += 2.0
		if m.gradientShift >= 360.0 {
			m.gradientShift = 0
		}

		m.glitchProgress += 0.05
		if m.glitchProgress >= 1.0 {
			m.glitchProgress = 0
			m.currentWord = m.targetWord
			if len(m.words) > 0 {
				m.targetWord = m.words[rand.Intn(len(m.words))]
			}
		}

		m.glitchText = glitchTransition(m.currentWord, m.targetWord, m.glitchProgress)

		if m.ready {
			m.viewport.SetContent(m.getContent())
		}
		return m, tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg {
			return glitchTickMsg(t)
		})

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		if !m.ready {
			m.viewport = viewport.New(msg.Width, msg.Height)
			m.viewport.YPosition = 0
			m.ready = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = msg.Height
		}
		m.viewport.SetContent(m.getContent())
		return m, nil
	}

	if m.ready {
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m HomeModel) View() string {
	if !m.ready {
		return "Loading..."
	}

	return m.viewport.View()
}

func (m HomeModel) getContent() string {
	asciiArt := []string{
		"███████      ███████",
		"█████████    ███████",
		"███████████  ███████",
		"  ███████████",
		"    ███████████",
		"       ██████████",
		"███████  ██████████",
		"███████    █████████",
		"███████      ███████",
	}

	var gradientLines []string

	for _, line := range asciiArt {
		var coloredLine string
		lineLen := len([]rune(line))

		for i, char := range line {
			hueShift := (float64(i)/float64(lineLen)*60.0 + m.gradientShift)
			color := shiftHue(m.baseColor, hueShift)

			charStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(color))
			coloredLine += charStyle.Render(string(char))
		}

		gradientLines = append(gradientLines, coloredLine)
	}

	asciiContent := lipgloss.JoinVertical(lipgloss.Left, gradientLines...)

	centeredAscii := lipgloss.Place(m.width, m.height-3, lipgloss.Center, lipgloss.Center, asciiContent)

	glitchStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(styles.GetRandomColor())).
		Bold(true).
		Width(m.width).
		Align(lipgloss.Center)

	finalContent := lipgloss.JoinVertical(
		lipgloss.Left,
		centeredAscii,
		"",
		glitchStyle.Render(m.glitchText),
	)

	return finalContent
}

func glitchTransition(current, target string, progress float64) string {
	glitchChars := "!@#$%^&*()_+-=[]{}|;:,.<>?/~`"

	maxLen := len(current)
	if len(target) > maxLen {
		maxLen = len(target)
	}

	result := make([]rune, maxLen)

	for i := 0; i < maxLen; i++ {
		charProgress := float64(i) / float64(maxLen)

		if progress < charProgress {
			if i < len(current) {
				result[i] = rune(current[i])
			} else {
				result[i] = ' '
			}
		} else if progress < charProgress+0.15 {
			result[i] = rune(glitchChars[rand.Intn(len(glitchChars))])
		} else {
			if i < len(target) {
				result[i] = rune(target[i])
			} else {
				result[i] = ' '
			}
		}
	}

	return strings.TrimRight(string(result), " ")
}

func shiftHue(hexColor string, degrees float64) string {
	if len(hexColor) > 0 && hexColor[0] == '#' {
		hexColor = hexColor[1:]
	}

	var r, g, b int
	fmt.Sscanf(hexColor, "%02x%02x%02x", &r, &g, &b)

	h, s, l := rgbToHSL(float64(r)/255.0, float64(g)/255.0, float64(b)/255.0)

	h = math.Mod(h+degrees, 360.0)

	rNew, gNew, bNew := hslToRGB(h, s, l)

	return fmt.Sprintf("#%02x%02x%02x", int(rNew*255), int(gNew*255), int(bNew*255))
}

func rgbToHSL(r, g, b float64) (h, s, l float64) {
	max := math.Max(math.Max(r, g), b)
	min := math.Min(math.Min(r, g), b)
	l = (max + min) / 2

	if max == min {
		h, s = 0, 0 // achromatic
	} else {
		d := max - min
		if l > 0.5 {
			s = d / (2 - max - min)
		} else {
			s = d / (max + min)
		}

		switch max {
		case r:
			h = (g - b) / d
			if g < b {
				h += 6
			}
		case g:
			h = (b-r)/d + 2
		case b:
			h = (r-g)/d + 4
		}
		h *= 60
	}
	return
}

func hslToRGB(h, s, l float64) (r, g, b float64) {
	if s == 0 {
		r, g, b = l, l, l // achromatic
	} else {
		var q float64
		if l < 0.5 {
			q = l * (1 + s)
		} else {
			q = l + s - l*s
		}
		p := 2*l - q
		r = hueToRGB(p, q, h+120)
		g = hueToRGB(p, q, h)
		b = hueToRGB(p, q, h-120)
	}
	return
}

func hueToRGB(p, q, t float64) float64 {
	if t < 0 {
		t += 360
	}
	if t > 360 {
		t -= 360
	}
	if t < 60 {
		return p + (q-p)*t/60
	}
	if t < 180 {
		return q
	}
	if t < 240 {
		return p + (q-p)*(240-t)/60
	}
	return p
}
