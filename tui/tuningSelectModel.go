package tui

import (
	"github.com/Wal-20/tui-tuner.git/audio"
	"github.com/Wal-20/tui-tuner.git/note"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

type tuningSelectModel struct {
	tuningList list.Model
	err        error // why the last attempt to open the mic failed
}

func newTuningSelectModel() tuningSelectModel {
	items := make([]list.Item, len(note.Tunings))

	for i, tuning := range note.Tunings {
		items[i] = tuningItem{
			tuning: tuning,
		}
	}

	delegate := list.NewDefaultDelegate()

	l := list.New(items, delegate, 40, 20)
	l.Title = "Select Tuning"

	return tuningSelectModel{tuningList: l}
}

func (m tuningSelectModel) Init() tea.Cmd {
	return nil
}

func (m tuningSelectModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			item, ok := m.tuningList.SelectedItem().(tuningItem)
			if !ok {
				return m, nil
			}

			readings, stop, err := audio.Listen()
			if err != nil {
				m.err = err
				return m, nil
			}

			// mainModel starts at zero size, so ask for the current one rather
			// than waiting for the next resize.
			return mainModel{
				selectedTuning: item,
				readings:       readings,
				stopAudio:      stop,
			}, tea.Batch(waitFor(readings), tea.WindowSize())

		}
	}

	var cmd tea.Cmd
	m.tuningList, cmd = m.tuningList.Update(msg)

	return m, cmd
}

func (m tuningSelectModel) View() string {
	if m.err != nil {
		return m.tuningList.View() + "\n" + errStyle.Render("couldn't open the microphone: "+m.err.Error())
	}
	return m.tuningList.View()
}

func RunSelectModel() (tea.Model, error) {
	return tea.NewProgram(newTuningSelectModel(), tea.WithAltScreen()).Run()
}
