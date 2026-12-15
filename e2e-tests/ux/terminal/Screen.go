// Package terminal implements the small subset of VT output needed to inspect
// a running TUI in tests. It is deliberately independent of the UI renderer.
package terminal

import "strconv"
import "strings"
import "sync"

type Screen struct {
	mutex   sync.Mutex
	width   int
	height  int
	cells   [][]rune
	x       int
	y       int
	wrap    bool
	pending []byte
}

func NewScreen(width int, height int) *Screen {

	screen := &Screen{

		width:  width,
		height: height,
		cells:  make([][]rune, height),
	}

	for row := range screen.cells {

		screen.cells[row] = []rune(strings.Repeat(" ", width))

	}

	return screen

}

func (screen *Screen) Resize(width int, height int) {

	screen.mutex.Lock()
	defer screen.mutex.Unlock()

	cells := make([][]rune, height)

	for row := range cells {

		cells[row] = []rune(strings.Repeat(" ", width))

		for column := 0; column < width && row < screen.height && column < screen.width; column++ {

			cells[row][column] = screen.cells[row][column]

		}

	}

	screen.width = width
	screen.height = height
	screen.cells = cells
	screen.x = min(screen.x, width-1)
	screen.y = min(screen.y, height-1)

}

func (screen *Screen) Write(data []byte) {

	screen.mutex.Lock()
	defer screen.mutex.Unlock()

	screen.pending = append(screen.pending, data...)
	complete := completePrefix(screen.pending)

	if complete <= 0 {

		return

	}

	runes := []rune(string(screen.pending[0:complete]))
	screen.pending = append([]byte{}, screen.pending[complete:]...)

	for index := 0; index < len(runes); index++ {

		char := runes[index]

		switch char {

		case 0x1b:
			index = screen.consumeEscape(runes, index)

		case '\r':
			screen.x = 0

		case '\n':
			screen.wrap = false
			screen.y++

			if screen.y >= screen.height {

				screen.scroll()

			}

		case '\b':

			if screen.x > 0 {

				screen.x--

			}

		case 0x07:
			// Bell

		default:

			if char >= 0x20 {

				screen.put(char)

			}

		}

	}

}

func (screen *Screen) consumeEscape(runes []rune, index int) int {

	if index+1 >= len(runes) {
		return index
	} else if runes[index+1] == '[' {
		return screen.consumeCSI(runes, index)
	} else if runes[index+1] == ']' {
		return screen.consumeOSC(runes, index)
	} else {
		return index + 1
	}

}

func (screen *Screen) consumeCSI(runes []rune, index int) int {

	end := index + 2

	for end < len(runes) && (runes[end] < 0x40 || runes[end] > 0x7e) {
		end++
	}

	if end >= len(runes) {
		return len(runes)
	} else {

		parameters := string(runes[index+2 : end])
		final := runes[end]

		if strings.HasPrefix(parameters, "?") == true {
			// Private modes such as alternate screen and bracketed paste do
			// not move the visible text cursor.
		} else if final == 'H' || final == 'f' {

			parts := strings.Split(parameters, ";")
			row := 1
			column := 1

			if len(parts) > 0 && parts[0] != "" {
				row, _ = strconv.Atoi(parts[0])
			}

			if len(parts) > 1 && parts[1] != "" {
				column, _ = strconv.Atoi(parts[1])
			}

			screen.y = max(0, min(screen.height-1, row-1))
			screen.x = max(0, min(screen.width-1, column-1))
			screen.wrap = false

		} else if final == 'J' {

			if parameters == "2" || parameters == "3" {

				for row := range screen.cells {
					screen.cells[row] = []rune(strings.Repeat(" ", screen.width))
				}

			} else if parameters == "" || parameters == "0" {
				screen.clearFrom(screen.x, screen.y)
			}

		} else if final == 'K' {

			start := 0
			end := screen.width

			if parameters == "0" {
				start = screen.x
			} else if parameters == "1" {
				end = screen.x + 1
			}

			if screen.y >= 0 && screen.y < screen.height {

				for column := start; column < end && column < screen.width; column++ {
					screen.cells[screen.y][column] = ' '
				}

			}

		} else if final == 'A' {

			screen.y = max(0, screen.y-screen.parseCount(parameters))

		} else if final == 'B' {

			screen.y = min(screen.height-1, screen.y+screen.parseCount(parameters))

		} else if final == 'C' {

			screen.x = min(screen.width-1, screen.x+screen.parseCount(parameters))

		} else if final == 'D' {

			screen.x = max(0, screen.x-screen.parseCount(parameters))

		} else if final == 'G' {

			screen.x = max(0, min(screen.width-1, screen.parseCount(parameters)-1))

		} else if final == 'd' {

			screen.y = max(0, min(screen.height-1, screen.parseCount(parameters)-1))

		}

		return end

	}

}

func (screen *Screen) consumeOSC(runes []rune, index int) int {

	end := index + 2

	for end < len(runes) {

		if runes[end] == 0x07 {
			break
		} else if runes[end] == 0x1b && end+1 < len(runes) && runes[end+1] == '\\' {

			end++
			break

		} else {
			end++
		}

	}

	return end

}

func (screen *Screen) parseCount(parameters string) int {

	if parameters == "" {
		return 1
	} else {

		value, err := strconv.Atoi(strings.Split(parameters, ";")[0])

		if err != nil || value < 1 {
			return 1
		} else {
			return value
		}

	}

}

func (screen *Screen) put(char rune) {

	if screen.x >= screen.width {

		screen.x = 0
		screen.y++
		screen.wrap = false

		if screen.y >= screen.height {

			screen.scroll()

		}

	}

	screen.cells[screen.y][screen.x] = char
	screen.x++
	screen.wrap = true

}

func (screen *Screen) scroll() {

	copy(screen.cells, screen.cells[1:])
	screen.cells[screen.height-1] = []rune(strings.Repeat(" ", screen.width))
	screen.y = screen.height - 1

}

func (screen *Screen) clearFrom(x int, y int) {

	if y < 0 || y >= screen.height {

		return

	}

	for column := x; column < screen.width; column++ {

		screen.cells[y][column] = ' '

	}

	for row := y + 1; row < screen.height; row++ {

		screen.cells[row] = []rune(strings.Repeat(" ", screen.width))

	}

}

func (screen *Screen) Lines() []string {

	screen.mutex.Lock()
	defer screen.mutex.Unlock()

	result := make([]string, 0, screen.height)

	for _, row := range screen.cells {

		result = append(result, strings.TrimRight(string(row), " "))

	}

	return result

}

func (screen *Screen) Text() string {

	return strings.Join(screen.Lines(), "\n")

}
