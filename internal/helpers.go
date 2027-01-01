package internal

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"math/rand/v2"
	"os"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	"charm.land/lipgloss/v2"
	"github.com/NimbleMarkets/ntcharts/barchart"
)

func FormatTime(seconds float64) string {
	total := int64(math.Floor(seconds))
	hours := total / 3600
	minutes := (total % 3600) / 60
	secs := total % 60

	return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, secs)
}

func InitSpinnerAndProgress() (spinner.Model, progress.Model, barchart.Model) {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#a54242"))

	p := progress.New(
		progress.WithoutPercentage(),
		progress.WithColors(lipgloss.Color("#cc6666"), lipgloss.Color("#cc6666")),
		progress.WithWidth(152),
	)
	b := barchart.New(33, 8, barchart.WithMaxValue(100))
	b.Push(barchart.BarData{Label: "", Values: []barchart.BarValue{{Value: rand.Float64() * 100}}})
	b.Push(barchart.BarData{Label: "", Values: []barchart.BarValue{{Value: rand.Float64() * 100}}})
	b.Push(barchart.BarData{Label: "", Values: []barchart.BarValue{{Value: rand.Float64() * 100}}})
	b.Push(barchart.BarData{Label: "", Values: []barchart.BarValue{{Value: rand.Float64() * 100}}})
	b.Push(barchart.BarData{Label: "", Values: []barchart.BarValue{{Value: rand.Float64() * 100}}})
	b.Push(barchart.BarData{Label: "", Values: []barchart.BarValue{{Value: rand.Float64() * 100}}})
	b.Push(barchart.BarData{Label: "", Values: []barchart.BarValue{{Value: rand.Float64() * 100}}})
	b.Push(barchart.BarData{Label: "", Values: []barchart.BarValue{{Value: rand.Float64() * 100}}})
	b.Push(barchart.BarData{Label: "", Values: []barchart.BarValue{{Value: rand.Float64() * 100}}})
	b.Push(barchart.BarData{Label: "", Values: []barchart.BarValue{{Value: rand.Float64() * 100}}})
	b.Push(barchart.BarData{Label: "", Values: []barchart.BarValue{{Value: rand.Float64() * 100}}})
	b.Draw()

	return s, p, b
}
func (m *model) updateChartData() {
	var barHeights [11]float64
	m.bar.Clear()

	for i := range 11 {
		var target float64
		if m.pausedFlag {
			target = rand.Float64() * 65
		}

		barHeights[i] += (target - barHeights[i]) * 0.15

		m.bar.Push(barchart.BarData{
			Label:  "",
			Values: []barchart.BarValue{{Value: barHeights[i]}},
		})
	}
	m.bar.Draw()
}

func DirExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, nil
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.desc }
func (i item) FilterValue() string { return i.title }

func newStyles(darkBG bool) styles {
	var s styles
	s.title = lipgloss.NewStyle().MarginLeft(2)
	s.item = lipgloss.NewStyle().PaddingLeft(4)
	s.selectedItem = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("170"))
	s.pagination = list.DefaultStyles(darkBG).PaginationStyle.PaddingLeft(4)
	s.help = list.DefaultStyles(darkBG).HelpStyle.PaddingLeft(4).PaddingBottom(1)
	s.quitText = lipgloss.NewStyle().Margin(1, 0, 2, 4)
	return s
}

func (m *model) updateStyles(isDark bool) {
	m.styles = newStyles(isDark)
	m.list.Styles.Title = m.styles.title
	m.list.Styles.PaginationStyle = m.styles.pagination
	m.list.Styles.HelpStyle = m.styles.help
}
