package ui

import (
	"charm.land/lipgloss/v2"
	"charm.land/tone"
)

const (
	listWidth  = 25
	listHeight = 14
)

var (
	titleStyle = lipgloss.NewStyle().PaddingLeft(2)

	listFrameStyle = lipgloss.NewStyle().
			Height(listHeight + 2).
			Border(lipgloss.NormalBorder()).
			BorderForeground(tone.Thunder).
			Width(listWidth)

	listItemStyle         = lipgloss.NewStyle()
	selectedListItemStyle = listItemStyle.Foreground(tone.Cheeky).Background(tone.BBQ)

	listFooterStyle = lipgloss.NewStyle().Foreground(tone.Squid)
)
