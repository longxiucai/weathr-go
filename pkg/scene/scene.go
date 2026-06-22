package scene

import (
	"github.com/longxiucai/weathr-go/pkg/render"
	"github.com/longxiucai/weathr-go/pkg/types"
)

type SceneLayout struct {
	GroundY    int
	ChimneyPos *int
	Width      int
	Height     int
}

type SceneContext struct {
	Conditions *types.WeatherConditions
	Palette    *Palette
}

type Palette struct {
	Sky      render.Color
	Ground   render.Color
	Building render.Color
	Text     render.Color
	Accent   render.Color
}

var DefaultPalette = Palette{
	Sky:      render.ColorLightBlue,
	Ground:   render.ColorGreen,
	Building: render.ColorYellow,
	Text:     render.ColorWhite,
	Accent:   render.ColorCyan,
}

type Scene interface {
	ID() string
	UpdateSize(width, height int)
	Render(r *render.TerminalRenderer, ctx *SceneContext) error
	Layout() SceneLayout
}

type WorldScene struct {
	width  int
	height int
}

func NewWorldScene(width, height int) *WorldScene {
	return &WorldScene{
		width:  width,
		height: height,
	}
}

func (s *WorldScene) ID() string {
	return "world"
}

func (s *WorldScene) UpdateSize(width, height int) {
	s.width = width
	s.height = height
}

func (s *WorldScene) Layout() SceneLayout {
	groundY := int(float64(s.height) * 0.85)
	chimneyX := s.width/2 + 3

	return SceneLayout{
		GroundY:    groundY,
		ChimneyPos: &chimneyX,
		Width:      s.width,
		Height:     s.height,
	}
}

func (s *WorldScene) Render(r *render.TerminalRenderer, ctx *SceneContext) error {
	layout := s.Layout()

	s.renderSky(r, layout, ctx)
	s.renderGround(r, layout, ctx)
	if ctx.Conditions.Sun.IsDay {
		s.renderCatsDay(r, layout, ctx)
	} else {
		s.renderCatsNight(r, layout, ctx)
	}
	s.renderTrees(r, layout, ctx)

	return nil
}

func (s *WorldScene) renderSky(r *render.TerminalRenderer, layout SceneLayout, ctx *SceneContext) {
	skyColor := ctx.Palette.Sky
	if !ctx.Conditions.Sun.IsDay {
		skyColor = render.ColorDarkGrey
	}

	for y := 0; y < layout.GroundY; y++ {
		for x := 0; x < s.width; x++ {
			r.RenderChar(x, y, ' ', skyColor)
		}
	}
}

// pseudoRand 确定性哈希，同一坐标始终返回相同值（0-99），地面纹理不会逐帧闪烁。
func pseudoRand(x, y int) uint32 {
	return ((uint32(x) ^ 0x5DEECE6) * (uint32(y) ^ 0xB)) % 100
}

func (s *WorldScene) renderGround(r *render.TerminalRenderer, layout SceneLayout, ctx *SceneContext) {
	isDay := ctx.Conditions.Sun.IsDay

	// 草地颜色：白天 Green，夜晚 DarkGreen（ANSI 16 色中 Green = code 32 即为较深的绿色）
	grassPrimary := render.ColorGreen
	grassSecondary := render.ColorGreen
	if !isDay {
		grassPrimary = render.ColorGreen
		grassSecondary = render.ColorDarkGrey
	}

	// 花朵颜色
	flowerColors := [4]render.Color{
		render.ColorMagenta, render.ColorRed, render.ColorCyan, render.ColorYellow,
	}
	if !isDay {
		flowerColors = [4]render.Color{
			render.ColorMagenta, render.ColorRed, render.ColorBlue, render.ColorYellow,
		}
	}

	// 泥土颜色：白天用 Yellow（棕色调），夜晚用 DarkGrey
	soilColor := render.ColorYellow
	if !isDay {
		soilColor = render.ColorDarkGrey
	}

	groundHeight := s.height - layout.GroundY

	for row := 0; row < groundHeight; row++ {
		y := layout.GroundY + row

		for x := 0; x < s.width; x++ {
			var ch rune
			var color render.Color

			if row == 0 {
				// 地表行：草丛 + 花朵
				rv := pseudoRand(x, row)
				switch {
				case rv < 5:
					// 5% 概率：花朵（颜色按位置循环）
					ch = '*'
					color = flowerColors[(x+row)%len(flowerColors)]
				case rv < 15:
					// 10% 概率：稀疏草丛
					ch = ','
					color = grassSecondary
				default:
					// 85% 概率：密集草丛
					ch = '^'
					color = grassPrimary
				}
			} else {
				// 地下行：泥土纹理
				rv := pseudoRand(x, row)
				switch {
				case rv < 20:
					ch = '~'
				case rv < 25:
					ch = '.'
				default:
					ch = ' '
				}
				color = soilColor
			}

			r.RenderChar(x, y, ch, color)
		}
	}
}

func (s *WorldScene) renderCatCommon(r *render.TerminalRenderer, xOffset, yOffset int, art []string, ctx *SceneContext, getColor func(row int, ch rune) render.Color) {
	for row, line := range art {
		for col, ch := range line {
			if ch != ' ' {
				x := xOffset + col
				y := yOffset + row
				if x >= 0 && x < s.width && y >= 0 && y < s.height {
					color := getColor(row, ch)
					r.RenderChar(x, y, ch, color)
				}
			}
		}
	}
}
func (s *WorldScene) renderCatsNight(r *render.TerminalRenderer, layout SceneLayout, ctx *SceneContext) {
	startY := layout.GroundY - 19

	sceneArt := []string{
		"                               /\\                                ",
		"                             _'=='_                               ",
		"               .          _-~......~-_           .               ",
		"             ___`---~~....................~~---`___              ",
		".___..----~~~~....................................~~~~----..___, ",
		" `=._________________________________________________________,=' ",
		"    @^^^^^^^^^^^^^^^^^^^^^^^^^I@oI^^^^^^^^^^^^^^^^^^^^^^^^^^@    ",
		"                              I@oI",
		"                              IOoI ",
		"                              I@0I  ",
		"     |\\---/|                  Io0I        _,'|            _.-'``-...__..--';)",
		"     | ,_, |                  IOoI       /_ \\'.      _..-',     ,--...--''' ",
		"      \\_`_/-..----.           I@0I      <\\    .`--'''      `    /'",
		"   ___/ `   ' ,\"\"+ \\          IO0I       `-';'             ;   ; ;",
		"  (__...'   __\\    |`.___.';  I0oI __..--''    ,__..---..'   .;.' ",
		"====(_,...'(_,.`__)/'.....+===I@oI(,__...--'=''=======(,..--''==",
		"  |  |  |  |  |  |  |  |  |   Io@I  |  |  |  |  |  |  |  |  |    ",
		"  |  |  |  |  |  |  |  |  |   I0oI  |  |  |  |  |  |  |  |  |    ",
		"  |  |  |  |  |  |  |  |  |   IOoI  |  |  |  |  |  |  |  |  |    ",
		"  |  |  |  |  |  |  |  |  |   I@oI  |  |  |  |  |  |  |  |  |    ",
	}

	nightColorFunc := func(row int, ch rune) render.Color {
		color := ctx.Palette.Building
		switch ch {
		case '.', '@', '`', '*', '^':
			color = render.ColorWhite
		case '~', '_', '=', '-':
			color = ctx.Palette.Accent
		}
		if ch == 'I' || ch == 'O' || ch == '@' || ch == 'o' || ch == '0' {
			color = ctx.Palette.Accent
		}
		if row > 8 && (ch == '_' || ch == '.' || ch == ':' || ch == '-' || ch == '`') {
			color = ctx.Palette.Building
		}
		if row > 15 {
			if ch == '|' {
				color = ctx.Palette.Accent
			}
			if ch == '_' || ch == '~' {
				color = ctx.Palette.Building
			}
		}
		return color
	}

	s.renderCatCommon(r, s.width/2-30, startY, sceneArt, ctx, nightColorFunc)
}

func (s *WorldScene) renderCatsDay(r *render.TerminalRenderer, layout SceneLayout, ctx *SceneContext) {
	startY := layout.GroundY - 19

	sceneArt := []string{
		"                               /\\",
		"                             _'=='_",
		"               .          _-~......~-_           .",
		"             ___`---~~....................~~---`___",
		".___..----~~~~....................................~~~~----..___,",
		" `=._________________________________________________________,='",
		"    @^^^^^^^^^^^^^^^^^^^^^^^^^I@oI^^^^^^^^^^^^^^^^^^^^^^^^^^@",
		"         /\\/|_    __/\\\\       I@oI    |\\___/|     /\\___/\\",
		"        /    -\\  /-   ~\\      IOoI    )     (     )    ~(",
		"        \\    =_YT_ =   /      I@0I   =\\     /=   =\\~    /=",
		"        /==*(`    `\\ ~ \\      Io0I     )===(       ) ~ (",
		"       /     \\     /    `\\    IOoI    /     \\     /     \\",
		"       |     |     ) ~   (    I@0I    |     |     ) ~   (",
		"      /       \\   /     ~ \\   IO0I   /       \\   /     ~ \\",
		"      \\       /   \\~     ~/   I0oI   \\       /   \\~     ~/",
		"=======\\__  _/=====\\__~__/====I@oI====\\__  _/=====\\/__~_/======",
		"  |  |  | ) ) |  |  | ((  |   Io@I  |  |( (  |  |  | ))  |  |",
		"  |  |  |( (  |  |  |  \\\\ |   I0oI  |  | ) ) |  |  |//|  |  |",
		"  |  |  | )_) |  |  |  |))|   IOoI  |  |(_(  |  |  (( |  |  |",
		"  |  |  |  |  |  |  |  (/ |   I@oI  |  |  |  |  |  |\\)|  |  |",
	}

	dayColorFunc := func(row int, ch rune) render.Color {
		color := ctx.Palette.Building
		switch ch {
		case '.', '@', '`', '*', '^':
			color = render.ColorWhite
		case '~', '_', '-', '=':
			color = ctx.Palette.Accent
		}
		if row >= 6 && row <= 14 {
			color = ctx.Palette.Building
		}
		if row > 5 && (ch == 'I' || ch == 'O' || ch == '@' || ch == 'o' || ch == '0') {
			color = ctx.Palette.Accent
		}
		if row > 14 && (ch == '|' || ch == ':') {
			color = ctx.Palette.Accent
		}
		if row > 14 && (ch == '_' || ch == ':' || ch == '~') {
			color = ctx.Palette.Building
		}
		return color
	}

	s.renderCatCommon(r, s.width/2-30, startY, sceneArt, ctx, dayColorFunc)
}

// 树木
func (s *WorldScene) renderTrees(r *render.TerminalRenderer, layout SceneLayout, ctx *SceneContext) {
	bigTree := []string{
		"                      @",
		"                @      \\@      @",
		"           @  v@.@ @._,@|@  .\\/,      ",
		"           `-.@\\/  .  \\ /@  @|/_@     ",
		"          @    \\\\@ _\\, y | \\//       ",
		"        @ _\\@._@_\\\\,@\\\\/ -.\\||@     ",
		"         @ `7-,--.`._||  / / ,@ @@     ",
		"          @/'     `-. `./ / |/_.'      ",
		"          @          |    |//          ",
		"                     |_    /           ",
		"                     |-   |            ",
		"                     |   =|            ",
		"                     |    |            ",
		"                     |    |            ",
		"                     |    |            ",
	}

	smallTree := []string{
		"               @  @   @  @    ",
		"           @ @._,@|@  .\\/,  ",
		"        `-.\\.  \\ /@  @|/_@ ",
		"          \\@_\\, @ | \\//    ",
		"        @\\@.@\\,@\\\\ / -.\\||@",
		"         `7--`._||/ / ,@ @@ ",
		"        @/'  `-. ` / |/_.   ",
		"                |  |//       ",
		"                |_  /        ",
		"                |- |         ",
		"                | =|         ",
		"                |` |         ",
	}

	foliageColor := render.ColorGreen
	trunkColor := render.ColorYellow

	if !ctx.Conditions.Sun.IsDay {
		foliageColor = render.ColorDarkGrey
		trunkColor = render.ColorDarkGrey
	}

	if ctx.Conditions.IsSnowing {
		foliageColor = render.ColorWhite
		trunkColor = render.ColorLightGrey
	}

	trees := []struct {
		x    int
		tree []string
	}{
		{s.width / 7, bigTree},
		{s.width / 4 * 3, smallTree},
	}

	for _, t := range trees {
		for row, line := range t.tree {
			y := layout.GroundY - len(t.tree) + row + 1
			for col, ch := range line {
				x := t.x + col
				if x >= 0 && x < s.width && y >= 0 && y < s.height {
					if ch == ' ' {
						continue
					}
					switch ch {
					case '@':
						r.RenderChar(x, y, ch, foliageColor)
					default:
						r.RenderChar(x, y, ch, trunkColor)
					}
				}
			}
		}
	}
}
