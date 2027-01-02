package editor

import (
	"fmt"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

// Video links are fixed at release time and independent of the open project.
const playlistID = "PLKouJZgrvwW4"
const playlistURL = "https://www.youtube.com/playlist?list=" + playlistID

// Keep playlist order in sync with shell.Navigation, followed by the Go finale.
var episodeVideoIDs = [...]string{
	"XTFceb100uc", // Palettes
	"ky1RFz28GGk", // Tiles
	"XZjUvzp9SjQ", // Sprites
	"SEW8PZ8Y2WY", // Entities
	"powGpkDXQr8", // Maps
	"niZtqjaB-Q8", // Sounds
	"8jnp7jk_g9w", // Emulator
	"pDuDeFr5dq4", // Logs
	"oE9ptBkcMMs", // Go
}

type helpSeries struct {
	selected int
	launch   <-chan error
	failed   bool
}

func (s *helpSeries) target(in interaction.Input, l helpLayout) string {
	if in.Pressed("help.playlist") || in.Left.Clicked && in.Cursor.In(l.playlist) {
		return playlistURL
	}
	for i, b := range l.watch {
		if in.Left.Clicked && in.Cursor.In(b) || i == s.selected && (in.Pressed("help.youtube") || in.Pressed("help.play")) {
			s.selected = i
			return "https://www.youtube.com/watch?v=" + episodeVideoIDs[i] + "&list=" + playlistID
		}
	}
	return ""
}

func (w *workspace) updateSeries(l helpLayout) {
	s, in := w.help.series, w.Events
	if in.Pressed("cancel") || in.Pressed("help.series") || in.Left.Clicked && in.Cursor.In(l.back) {
		w.help.series = nil
		return
	}
	select {
	case err := <-s.launch:
		s.failed = err != nil
		s.launch = nil
	default:
	}
	count := len(episodeVideoIDs)
	if in.Pressed("help.down") || in.Pressed("help.next") {
		s.selected = (s.selected + 1) % count
	} else if in.Pressed("help.up") || in.Pressed("help.previous") {
		s.selected = (s.selected + count - 1) % count
	}
	if s.launch == nil {
		if url := s.target(in, l); url != "" {
			s.failed = false
			s.launch = openExternal(url)
		}
	}
}

func (p welcomePainter) drawEpisode(l helpLayout) {
	r := l.series
	p.surface(r, ink.Base, ink.Line)
	p.image("pip", boxAt(r.Min.X+12, r.Min.Y+12, 86, 78), nil)
	series := shell.Projects["videoSeries"]
	for i, item := range shell.Navigation {
		if item.Tab != p.Tab {
			continue
		}
		episode := shell.Projects["episode"+item.Label]
		x, y := r.Min.X+110, r.Min.Y+13
		p.label(x, y, 14, fmt.Sprintf(series.Message, i+1), ink.Course, true)
		p.label(x, y+23, 18, series.Title+"  ·  "+episode.Title, ink.Primary, true)
		p.line(boxAt(x, y+49, l.episodes.Min.X-x-5, 28), 15, episode.Message, theme.SecondaryText, false)
		break
	}
	p.surface(l.episodes, ink.Blue, nil)
	p.helpLink(l.episodes, "Play", series.Confirm)
	ui.Hint(p.dst, l.episodes, interaction.Shortcut("help.series").Hint(series.Confirm))
}

func (p welcomePainter) drawSeries(l helpLayout) {
	s := p.help.series
	series, intro := shell.Projects["videoSeries"], shell.Projects["seriesIntro"]
	playlist, video := shell.Projects["seriesPlaylist"], shell.Projects["seriesYouTube"]
	x, y := l.panel.Min.X+26, l.panel.Min.Y
	p.image("pip", boxAt(x, y+12, 74, 67), nil)
	p.label(x+90, y+17, 23, series.Title, ink.Primary, true)
	p.label(x+90, y+50, 15, intro.Title, theme.SecondaryText, false)
	p.helpLink(l.playlist, "Forward", playlist.Title)
	ui.Hint(p.dst, l.playlist, interaction.Shortcut("help.playlist").Hint(playlist.Confirm))
	p.helpLink(l.close, "Close", shell.Projects["helpClose"].Title)
	ui.FillRect(p.dst, boxAt(x, y+86, l.panel.Dx()-52, 1), theme.Border)
	for i, button := range l.watch {
		label, icon, episode := shell.Projects["episodeGo"].Message, "Build", shell.Projects["episodeGo"]
		row := boxAt(x, y+94+i*38, l.panel.Dx()-52, 38)
		if i < len(shell.Navigation) {
			item := shell.Navigation[i]
			label, icon, episode = item.Label, item.Label, shell.Projects["episode"+item.Label]
		}
		if i == s.selected {
			p.surface(row, ink.Blue, nil)
		}
		cy := row.Min.Y + 9
		p.label(x+12, cy, 15, fmt.Sprintf("%02d", i+1), ink.Course, true)
		ui.DrawActionIcon(p.dst, icon, float32(x+62), float32(cy+10), ink.Primary)
		p.label(x+88, cy, 16, label, ink.Primary, true)
		p.label(x+264, cy, 16, episode.Title, ink.Primary, false)
		p.helpLink(button, "Play", video.Title)
		ui.Hint(p.dst, button, interaction.Shortcut("help.youtube").Hint(video.Confirm))
	}
	ui.FillRect(p.dst, boxAt(x, l.panel.Max.Y-76, l.panel.Dx()-52, 1), theme.Border)
	if s.failed {
		p.paragraph(x, l.back.Min.Y, 320, 2, video.Message, theme.Warning)
	} else {
		p.label(x, l.back.Min.Y+11, 15, intro.Message, theme.SecondaryText, false)
	}
	back := shell.Projects["helpGIF"].Confirm
	p.helpLink(l.back, "Back", back)
	ui.Hint(p.dst, l.back, interaction.Shortcut("cancel").Hint(back))
}
