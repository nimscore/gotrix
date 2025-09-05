package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type state int

const (
	menu state = iota
	s3Bucket
	s3Region
	s3Endpoint
	turnHost
	turnPort
	turnSecret
	result
)

type model struct {
	state      state
	cursor     int
	options    []string
	s3Config   map[string]string
	turnConfig map[string]string
	input      string
	message    string
}

var titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FAFAFA")).Background(lipgloss.Color("#7D56F4")).Padding(0, 1)
var selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6188")).Bold(true)
var normalStyle = lipgloss.NewStyle()

func main() {
	m := model{
		state:      menu,
		options:    []string{"S3", "TURN", "Выход"},
		s3Config:   make(map[string]string),
		turnConfig: make(map[string]string),
	}

	p := tea.NewProgram(m)
	if err := p.Start(); err != nil {
		fmt.Println("Ошибка запуска:", err)
		os.Exit(1)
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.state {

		case menu:
			switch msg.String() {
			case "up", "k":
				if m.cursor > 0 {
					m.cursor--
				}
			case "down", "j":
				if m.cursor < len(m.options)-1 {
					m.cursor++
				}
			case "enter":
				switch m.options[m.cursor] {
				case "S3":
					m.state = s3Bucket
					m.input = ""
				case "TURN":
					m.state = turnHost
					m.input = ""
				case "Выход":
					return m, tea.Quit
				}
			case "ctrl+c", "q":
				return m, tea.Quit
			}

		// Ввод полей S3
		case s3Bucket:
			switch msg.String() {
			case "enter":
				m.s3Config["bucket"] = m.input
				m.state = s3Region
				m.input = ""
			case "ctrl+c", "esc":
				m.state = menu
			default:
				m.input += msg.String()
			}
		case s3Region:
			switch msg.String() {
			case "enter":
				m.s3Config["region"] = m.input
				m.state = s3Endpoint
				m.input = ""
			case "ctrl+c", "esc":
				m.state = menu
			default:
				m.input += msg.String()
			}
		case s3Endpoint:
			switch msg.String() {
			case "enter":
				m.s3Config["endpoint"] = m.input
				m.message = fmt.Sprintf("S3 настроено: bucket=%s, region=%s, endpoint=%s",
					m.s3Config["bucket"], m.s3Config["region"], m.s3Config["endpoint"])
				m.state = result
			case "ctrl+c", "esc":
				m.state = menu
			default:
				m.input += msg.String()
			}

		// Ввод полей TURN
		case turnHost:
			switch msg.String() {
			case "enter":
				m.turnConfig["host"] = m.input
				m.state = turnPort
				m.input = ""
			case "ctrl+c", "esc":
				m.state = menu
			default:
				m.input += msg.String()
			}
		case turnPort:
			switch msg.String() {
			case "enter":
				m.turnConfig["port"] = m.input
				m.state = turnSecret
				m.input = ""
			case "ctrl+c", "esc":
				m.state = menu
			default:
				m.input += msg.String()
			}
		case turnSecret:
			switch msg.String() {
			case "enter":
				m.turnConfig["secret"] = m.input
				m.message = fmt.Sprintf("TURN настроен: host=%s, port=%s, secret=%s",
					m.turnConfig["host"], m.turnConfig["port"], m.turnConfig["secret"])
				m.state = result
			case "ctrl+c", "esc":
				m.state = menu
			default:
				m.input += msg.String()
			}

		case result:
			// Любая клавиша возвращает в меню
			m.state = menu
			m.cursor = 0
			m.input = ""
			m.message = ""
		}
	}

	return m, nil
}

func (m model) View() string {
	switch m.state {
	case menu:
		s := titleStyle.Render("Matrix CLI Настройка") + "\n\n"
		for i, option := range m.options {
			cursor := "  "
			style := normalStyle
			if i == m.cursor {
				cursor = "> "
				style = selectedStyle
			}
			s += fmt.Sprintf("%s%s\n", cursor, style.Render(option))
		}
		s += "\nИспользуйте стрелки вверх/вниз и Enter для выбора."
		return s

	case s3Bucket:
		return "Введите имя S3 bucket:\n> " + m.input
	case s3Region:
		return "Введите регион S3:\n> " + m.input
	case s3Endpoint:
		return "Введите endpoint S3:\n> " + m.input

	case turnHost:
		return "Введите host TURN-сервера:\n> " + m.input
	case turnPort:
		return "Введите port TURN-сервера:\n> " + m.input
	case turnSecret:
		return "Введите shared secret TURN-сервера:\n> " + m.input

	case result:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#50FA7B")).Render(m.message + "\n\nНажмите любую клавишу для возврата в меню.")
	}
	return ""
}
