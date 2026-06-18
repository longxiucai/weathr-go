package render

import (
	"fmt"
	"os"
	"sync"
	"time"

	"golang.org/x/term"
)

const (
	MinTerminalWidth  = 70
	MinTerminalHeight = 20
	MaxTerminalWidth  = 1000
	MaxTerminalHeight = 500
)

type Color int

const (
	ColorReset Color = iota
	ColorBlack
	ColorRed
	ColorGreen
	ColorYellow
	ColorBlue
	ColorMagenta
	ColorCyan
	ColorWhite
	ColorDarkGrey
	ColorLightGrey
	ColorLightRed
	ColorLightGreen
	ColorLightYellow
	ColorLightBlue
	ColorLightMagenta
	ColorLightCyan
	ColorLightWhite
)

// NewColor 创建一个 RGB 颜色（映射到最接近的 ANSI 颜色）
func NewColor(r, g, b uint8) Color {
	// 简化：根据亮度映射到可用颜色
	brightness := (int(r) + int(g) + int(b)) / 3

	// 检测特定颜色
	if r > 200 && g > 200 && b > 200 {
		return ColorWhite
	}
	if r < 50 && g < 50 && b < 50 {
		return ColorBlack
	}
	if r > 150 && g < 100 && b < 100 {
		return ColorLightRed
	}
	if r < 100 && g > 150 && b < 100 {
		return ColorLightGreen
	}
	if r < 100 && g < 100 && b > 150 {
		return ColorLightBlue
	}
	if r > 150 && g > 150 && b < 100 {
		return ColorLightYellow
	}
	if r < 100 && g > 150 && b > 150 {
		return ColorLightCyan
	}
	if r > 150 && g < 100 && b > 150 {
		return ColorLightMagenta
	}

	// 根据亮度返回灰色
	if brightness > 180 {
		return ColorLightGrey
	}
	if brightness > 100 {
		return ColorDarkGrey
	}
	return ColorBlack
}

func clampSize(width, height int) (int, int) {
	if width < MinTerminalWidth {
		width = MinTerminalWidth
	}
	if width > MaxTerminalWidth {
		width = MaxTerminalWidth
	}
	if height < MinTerminalHeight {
		height = MinTerminalHeight
	}
	if height > MaxTerminalHeight {
		height = MaxTerminalHeight
	}
	return width, height
}

type Cell struct {
	Character rune
	Color     Color
	IsWide    bool // 标记该位置是否被宽字符占用（右半部分）
}

func (c Cell) Equals(other Cell) bool {
	return c.Character == other.Character && c.Color == other.Color
}

type TerminalRenderer struct {
	width      int
	height     int
	buffer     []Cell
	lastBuffer []Cell
	mu         sync.Mutex
	oldState   *term.State

	// Status log display
	statusText   string
	statusColor  Color
	statusExpire time.Time
}

func NewTerminalRenderer() (*TerminalRenderer, error) {
	fd := int(os.Stdout.Fd())
	if !term.IsTerminal(fd) {
		return nil, &TerminalError{Kind: "NotATty", Message: "Not a terminal"}
	}

	width, height, err := term.GetSize(fd)
	if err != nil {
		return nil, &TerminalError{Kind: "SizeError", Message: fmt.Sprintf("Cannot get terminal size: %v", err)}
	}

	width, height = clampSize(width, height)

	bufferSize := width * height
	buffer := make([]Cell, bufferSize)
	lastBuffer := make([]Cell, bufferSize)

	for i := 0; i < bufferSize; i++ {
		buffer[i] = Cell{Character: ' ', Color: ColorReset}
		lastBuffer[i] = Cell{Character: ' ', Color: ColorReset}
	}

	return &TerminalRenderer{
		width:      width,
		height:     height,
		buffer:     buffer,
		lastBuffer: lastBuffer,
	}, nil
}

func (r *TerminalRenderer) Init() error {
	var err error
	r.oldState, err = term.MakeRaw(int(os.Stdout.Fd()))
	if err != nil {
		return &TerminalError{Kind: "RawModeError", Message: fmt.Sprintf("Cannot enable raw mode: %v", err)}
	}

	fmt.Print("\x1b[?1049h")
	fmt.Print("\x1b[?25l")

	return nil
}

func (r *TerminalRenderer) Cleanup() error {
	fmt.Print("\x1b[?1049l")
	fmt.Print("\x1b[?25h")
	fmt.Print("\x1b[0m")

	if r.oldState != nil {
		return term.Restore(int(os.Stdout.Fd()), r.oldState)
	}
	return nil
}

func (r *TerminalRenderer) ManualResize(width, height int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	width, height = clampSize(width, height)

	if width != r.width || height != r.height {
		r.width = width
		r.height = height
		bufferSize := width * height
		r.buffer = make([]Cell, bufferSize)
		r.lastBuffer = make([]Cell, bufferSize)

		for i := 0; i < bufferSize; i++ {
			r.buffer[i] = Cell{Character: ' ', Color: ColorReset}
			r.lastBuffer[i] = Cell{Character: ' ', Color: ColorReset}
		}

		fmt.Print("\x1b[2J")
	}
}

func (r *TerminalRenderer) GetSize() (int, int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.width, r.height
}

func (r *TerminalRenderer) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := range r.buffer {
		r.buffer[i] = Cell{Character: ' ', Color: ColorReset}
	}
}

func (r *TerminalRenderer) RenderCenteredColored(lines []string, startRow int, color Color) {
	r.mu.Lock()
	defer r.mu.Unlock()

	maxWidth := 0
	for _, line := range lines {
		if len(line) > maxWidth {
			maxWidth = len(line)
		}
	}

	startCol := 0
	if r.width > maxWidth {
		startCol = (r.width - maxWidth) / 2
	}

	for idx, line := range lines {
		row := startRow + idx
		if row >= r.height {
			break
		}

		for charIdx, ch := range line {
			col := startCol + charIdx
			if col >= r.width {
				break
			}

			bufferIdx := row*r.width + col
			if bufferIdx < len(r.buffer) {
				r.buffer[bufferIdx] = Cell{Character: ch, Color: color}
			}
		}
	}
}

func (r *TerminalRenderer) RenderLineColored(x, y int, text string, color Color) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if y >= r.height {
		return
	}

	// 计算字符宽度：中文等全角字符占2列，英文等半角字符占1列
	getCharWidth := func(ch rune) int {
		if ch >= 0x1100 &&
			(ch <= 0x115F || // Hangul Jamo
				ch == 0x2329 || ch == 0x232A ||
				(ch >= 0x2E80 && ch <= 0xA4CF && ch != 0x303F) || // CJK
				(ch >= 0xAC00 && ch <= 0xD7A3) || // Hangul Syllables
				(ch >= 0xF900 && ch <= 0xFAFF) || // CJK Compatibility Ideographs
				(ch >= 0xFE10 && ch <= 0xFE1F) || // Vertical Forms
				(ch >= 0xFE30 && ch <= 0xFE4F) || // CJK Compatibility Forms
				(ch >= 0xFF01 && ch <= 0xFF60) || // Halfwidth and Fullwidth Forms
				(ch >= 0xFFE0 && ch <= 0xFFE6) ||
				(ch >= 0x20000 && ch <= 0x2FFFD) ||
				(ch >= 0x30000 && ch <= 0x3FFFD)) {
			return 2
		}
		return 1
	}

	col := x
	for _, ch := range text {
		width := getCharWidth(ch)

		// 检查是否有足够空间渲染这个字符（考虑字符宽度）
		if col+width > r.width {
			break
		}

		bufferIdx := y*r.width + col
		if bufferIdx < len(r.buffer) {
			r.buffer[bufferIdx] = Cell{Character: ch, Color: color, IsWide: false}
			// 对于宽字符，标记下一个位置为被占用（避免被雨雪覆盖）
			if width == 2 && col+1 < r.width && bufferIdx+1 < len(r.buffer) {
				r.buffer[bufferIdx+1] = Cell{Character: 0, Color: color, IsWide: true}
			}
		}

		col += width
	}
}

func (r *TerminalRenderer) RenderChar(x, y int, ch rune, color Color) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if x < 0 || y < 0 || x >= r.width || y >= r.height {
		return
	}

	bufferIdx := y*r.width + x
	if bufferIdx < len(r.buffer) {
		// 如果这个位置被宽字符占用（右半部分），不要覆盖它
		if r.buffer[bufferIdx].IsWide {
			return
		}
		r.buffer[bufferIdx] = Cell{Character: ch, Color: color, IsWide: false}
	}
}

// ShowStatus displays a status message at the bottom-left of the screen.
// Long messages are automatically wrapped into multiple lines.
// The message automatically disappears after the specified duration.
// Safe to call from any goroutine.
func (r *TerminalRenderer) ShowStatus(msg string, color Color, duration time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.statusText = msg
	r.statusColor = color
	r.statusExpire = time.Now().Add(duration)
}

// RenderStatus draws the current status message into the buffer if not expired.
// Call this during the render loop, before Flush().
func (r *TerminalRenderer) RenderStatus() {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.statusText == "" {
		return
	}

	if time.Now().After(r.statusExpire) {
		r.statusText = ""
		return
	}

	const maxLines = 5
	const marginLeft = 2

	availWidth := r.width - marginLeft*2
	if availWidth <= 0 {
		return
	}

	// Wrap message into lines
	var lines []string
	remaining := r.statusText
	for len(remaining) > 0 {
		if len(remaining) <= availWidth {
			lines = append(lines, remaining)
			break
		}
		lines = append(lines, remaining[:availWidth])
		remaining = remaining[availWidth:]
		if len(lines) >= maxLines {
			break
		}
	}

	// Render from bottom up: last line at row height-2, above that height-3, ...
	for i, line := range lines {
		y := r.height - 2 - (len(lines) - 1 - i)
		if y < 0 || y >= r.height {
			continue
		}
		col := marginLeft
		for _, ch := range line {
			if col >= r.width {
				break
			}
			bufferIdx := y*r.width + col
			if bufferIdx < len(r.buffer) {
				r.buffer[bufferIdx] = Cell{Character: ch, Color: r.statusColor, IsWide: false}
			}
			col++
		}
	}
}

func (r *TerminalRenderer) Flush() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var output []byte
	currentColor := ColorReset
	lastX, lastY := -1, -1

	for y := 0; y < r.height; y++ {
		for x := 0; x < r.width; x++ {
			idx := y*r.width + x

			if idx >= len(r.buffer) || idx >= len(r.lastBuffer) {
				continue
			}

			cell := r.buffer[idx]
			lastCell := r.lastBuffer[idx]

			// 跳过被宽字符占用的位置（右半部分）
			if cell.IsWide {
				continue
			}

			if !cell.Equals(lastCell) {
				if lastX+1 != x || lastY != y {
					output = append(output, fmt.Sprintf("\x1b[%d;%dH", y+1, x+1)...)
				}

				if cell.Color != currentColor {
					output = append(output, colorCode(cell.Color)...)
					currentColor = cell.Color
				}

				output = append(output, string(cell.Character)...)
				lastX, lastY = x, y
			}
		}
	}

	if currentColor != ColorReset {
		output = append(output, "\x1b[0m"...)
	}

	_, err := os.Stdout.Write(output)
	if err != nil {
		return err
	}

	r.lastBuffer, r.buffer = r.buffer, r.lastBuffer
	for i := range r.buffer {
		r.buffer[i] = Cell{Character: ' ', Color: ColorReset}
	}

	return nil
}

func colorCode(color Color) []byte {
	var code int
	switch color {
	case ColorReset:
		return []byte("\x1b[0m")
	case ColorBlack:
		code = 30
	case ColorRed:
		code = 31
	case ColorGreen:
		code = 32
	case ColorYellow:
		code = 33
	case ColorBlue:
		code = 34
	case ColorMagenta:
		code = 35
	case ColorCyan:
		code = 36
	case ColorWhite:
		code = 37
	case ColorDarkGrey:
		code = 90
	case ColorLightGrey:
		code = 37
	case ColorLightRed:
		code = 91
	case ColorLightGreen:
		code = 92
	case ColorLightYellow:
		code = 93
	case ColorLightBlue:
		code = 94
	case ColorLightMagenta:
		code = 95
	case ColorLightCyan:
		code = 96
	case ColorLightWhite:
		code = 97
	default:
		return []byte("\x1b[0m")
	}
	return []byte(fmt.Sprintf("\x1b[%dm", code))
}

type TerminalError struct {
	Kind    string
	Message string
}

func (e *TerminalError) Error() string {
	return fmt.Sprintf("%s: %s", e.Kind, e.Message)
}

func (e *TerminalError) UserFriendlyMessage() string {
	switch e.Kind {
	case "NotATty":
		return "This application must be run in a terminal"
	case "SizeError":
		return fmt.Sprintf("Cannot determine terminal size: %s", e.Message)
	case "RawModeError":
		return fmt.Sprintf("Cannot enable terminal raw mode: %s", e.Message)
	default:
		return e.Message
	}
}
