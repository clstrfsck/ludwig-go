package window

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"ludwig-go/internal/terminal"
)

// painter draws a grid's view. Its sizes are in the device's pixels, and
// whole, so that neighbouring cells meet exactly.
type painter struct {
	fonts        *fonts
	size         float64
	cellW, cellH int
	baseline     int // down from the top of a cell
	thickness    int // of a light line
	margin       int // left blank at the left, right and bottom of the screen
}

func (p *painter) setSize(size float64) {
	p.size = size
	face := p.fonts.chosen[0].at(size)
	m := face.Metrics()
	// A font that is not monospaced needs room for its widest letter.
	widest := 0.0
	for ch := '!'; ch <= '~'; ch++ {
		widest = max(widest, advanceOf(string(ch), face))
	}
	p.cellW = max(roundInt(widest), 1)
	p.cellH = max(roundInt(m.HAscent+m.HDescent+m.HLineGap), 1)
	p.baseline = roundInt(m.HAscent + m.HLineGap/2)
	p.thickness = max(roundInt(size/14), 1)
}

func advanceOf(str string, face text.Face) float64 {
	return text.AdvanceAt(str, len(str), face)
}

func roundInt(f float64) int {
	return int(f + 0.5)
}

func (p *painter) draw(screen *ebiten.Image, view *terminal.GridView) {
	blank := lookOf(view, terminal.GridCell{})
	screen.Fill(blank.bg)
	cursorX, cursorWidth := cursorCells(view)
	// Every background comes before any text, so that a glyph that leans
	// out of its cell is not cut off by the next one's background.
	looks := make([][]look, len(view.Cells))
	for y, row := range view.Cells {
		looks[y] = make([]look, len(row))
		for x, cell := range row {
			l := lookOf(view, cell)
			if y == view.CursorY && x >= cursorX && x < cursorX+cursorWidth {
				l = underCursor(view, l)
			}
			looks[y][x] = l
			if l.bg != blank.bg {
				fill(screen, p.cellRect(x, y, 1), l.bg)
			}
		}
	}
	for y, row := range view.Cells {
		for x, cell := range row {
			p.drawText(screen, x, y, cell, looks[y][x])
		}
	}
}

func (p *painter) cellRect(x, y, width int) image.Rectangle {
	return image.Rect(x*p.cellW, y*p.cellH, (x+width)*p.cellW, (y+1)*p.cellH).Add(image.Pt(p.margin, 0))
}

// screenSize returns the size of a screen that just holds a grid.
func (p *painter) screenSize(columns, rows int) image.Point {
	return image.Pt(columns*p.cellW+2*p.margin, rows*p.cellH+p.margin)
}

// gridSize returns how many whole cells fit on a screen.
func (p *painter) gridSize(screen image.Point) (columns, rows int) {
	return (screen.X - 2*p.margin) / p.cellW, (screen.Y - p.margin) / p.cellH
}

func (p *painter) drawText(screen *ebiten.Image, x, y int, cell terminal.GridCell, l look) {
	if cell.Width == 0 {
		return
	}
	rect := p.cellRect(x, y, cell.Width)
	if l.underline {
		top := rect.Min.Y + p.baseline + p.thickness
		fill(screen, image.Rect(rect.Min.X, top, rect.Max.X, top+p.thickness), l.fg)
	}
	switch {
	case cell.Text == " ":
	case p.drawBox(screen, rect, cell.Text, l.fg):
	default:
		p.drawCluster(screen, rect, cell.Text, l)
	}
}

func (p *painter) drawBox(screen *ebiten.Image, rect image.Rectangle, cluster string, c color.RGBA) bool {
	r, ok := onlyRune(cluster)
	if !ok {
		return false
	}
	if bars := boxBars(r, rect, p.thickness); bars != nil {
		for _, bar := range bars {
			fill(screen, bar, c)
		}
		return true
	}
	if arc, ok := boxArc(r, rect, p.thickness); ok {
		var path vector.Path
		path.MoveTo(arc.from[0], arc.from[1])
		path.ArcTo(arc.corner[0], arc.corner[1], arc.to[0], arc.to[1], arc.radius)
		path.LineTo(arc.to[0], arc.to[1])
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(c)
		vector.StrokePath(screen, &path, &vector.StrokeOptions{Width: float32(p.thickness)}, op)
		return true
	}
	return false
}

// drawCluster draws a cluster on the row's baseline, in the middle of its
// cells. One from a fallback font that is too wide for them is made smaller.
func (p *painter) drawCluster(screen *ebiten.Image, rect image.Rectangle, cluster string, l look) {
	cluster, font := p.fonts.find(cluster, l.bold, l.italic)
	face := font.at(p.size)
	advance, width := advanceOf(cluster, face), float64(rect.Dx())
	// The font the cells are measured by may be wider by a rounded fraction.
	if advance > width+1 {
		face = font.at(p.size * width / advance)
		advance = width
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(
		float64(rect.Min.X)+float64(roundInt((width-advance)/2)),
		float64(rect.Min.Y+p.baseline)-face.Metrics().HAscent,
	)
	op.ColorScale.ScaleWithColor(l.fg)
	text.Draw(screen, cluster, face, op)
}

func fill(screen *ebiten.Image, rect image.Rectangle, c color.RGBA) {
	screen.SubImage(rect).(*ebiten.Image).Fill(c)
}

func onlyRune(cluster string) (rune, bool) {
	runes := []rune(cluster)
	if len(runes) != 1 {
		return 0, false
	}
	return runes[0], true
}
