package game

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"math/rand"
	"strconv"

	"gaia.com/assets"
	"gaia.com/internal/camera"
	"gaia.com/internal/fx"
	"gaia.com/internal/hud"
	"gaia.com/internal/level"
	"gaia.com/internal/player"
	"gaia.com/internal/progress"
	"gaia.com/internal/scene"
	"gaia.com/internal/sfx"
	"gaia.com/internal/world"
	leveldata "gaia.com/levels"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	// The game is laid out for this size and scaled to the window, so text
	// and the HUD always fit whatever the window or screen size.
	screenWidth        = 1280
	screenHeight       = 720
	delta              = 1.0 / 60
	titleSeconds       = 3.2
	hintSeconds        = 7.0
	celebrationSeconds = 6.0 // after this the next level loads (or replay is offered)
	comboWindow        = 0.9 // pickups closer together than this climb the scale
	comboEvery         = 5   // every this many quick pickups in a row is cheered
	fireworkSeconds    = 0.35
)

var levelTitles = map[string]string{
	level.CircusID:   "קרקס",
	level.DoughnutID: "דונאט",
}

var levelNumbers = map[string]string{
	level.CircusID:   "שלב 1",
	level.DoughnutID: "שלב 2",
}

var (
	gold  = color.RGBA{255, 232, 110, 255}
	pink  = color.RGBA{255, 160, 205, 255}
	white = color.RGBA{255, 255, 255, 255}
)

type Game struct {
	catalog     *assets.Catalog
	levels      *level.Manager
	players     *player.Players
	renderer    *scene.Renderer
	hud         *hud.HUD
	progress    *progress.Progress
	confetti    *hud.Confetti
	world       *world.World
	fx          *fx.FX
	sfx         *sfx.Player
	camera      camera.Camera
	width       int
	height      int
	items       []progress.Item
	finishes    []progress.Rect
	finishImage *ebiten.Image
	finishX     float64

	levelSeconds float64 // time since the current level started (for the title)
	celebrating  bool
	celebrateFor float64
	combo        int
	sinceCollect float64
	starPop      float64
	bunnyPop     float64
	trailIn      float64
	fireworkIn   float64
	treats       int // collectibles in the current level
	gaiaIcon     *ebiten.Image
	touch        touchControls
	input        func() player.Input // keyboard; the screenshot tool scripts it
}

func NewGame() (*Game, error) {
	catalog, err := assets.Load()
	if err != nil {
		return nil, fmt.Errorf("load game assets: %w", err)
	}
	levels, err := level.NewManagerFrom(leveldata.Files, catalog.HasSprite)
	if err != nil {
		return nil, fmt.Errorf("load game levels: %w", err)
	}
	players, err := player.New(catalog)
	if err != nil {
		return nil, fmt.Errorf("initialize players: %w", err)
	}
	overlay, err := hud.New()
	if err != nil {
		return nil, fmt.Errorf("initialize hud: %w", err)
	}
	overlay.ScreenWidth = screenWidth
	sprite := func(id string) *ebiten.Image {
		if s, ok := catalog.Sprite(id); ok {
			return s.Image
		}
		return nil
	}
	game := &Game{
		catalog:  catalog,
		levels:   levels,
		players:  players,
		renderer: scene.NewRenderer(catalog),
		hud:      overlay,
		progress: progress.New(),
		confetti: hud.NewConfetti(),
		world:    world.New(catalog),
		fx:       fx.New(sprite("doughnut/star"), sprite("doughnut/heart")),
		sfx:      sfx.New(),
		width:    screenWidth,
		height:   screenHeight,
		input:    readInput,
	}
	if idle, ok := catalog.Animation("gaia", "idle"); ok && len(idle.Frames) > 0 {
		game.gaiaIcon = idle.Frames[0]
	}
	if err := game.startLevel(level.CircusID, false); err != nil {
		return nil, err
	}
	return game, nil
}

func (g *Game) spriteInfo(id string) (progress.SpriteInfo, bool) {
	sprite, ok := g.catalog.Sprite(id)
	if !ok {
		return progress.SpriteInfo{}, false
	}
	b := sprite.Image.Bounds()
	return progress.SpriteInfo{
		Width: float64(b.Dx()), Height: float64(b.Dy()),
		Collectible: sprite.Collectible, Finish: sprite.Finish,
	}, true
}

// startLevel loads a level; keepParade carries the bunny friends along when
// moving on from Circus to Doughnut.
func (g *Game) startLevel(id string, keepParade bool) error {
	if err := g.levels.SelectLevel(id); err != nil {
		return err
	}
	current := g.levels.Current()
	frame := g.levels.CurrentFrame()
	g.items, g.finishes = progress.BuildTargets(frame.Placements, g.spriteInfo)
	g.finishImage = nil
	g.finishX = float64(current.Width)
	for _, placement := range frame.Placements {
		if placement.Parallax > 0 {
			continue
		}
		if sprite, ok := g.catalog.Sprite(placement.AssetID); ok && sprite.Finish {
			g.finishImage = sprite.Image
			g.finishX = placement.X + float64(sprite.Image.Bounds().Dx())*placement.Scale/2
			break
		}
	}
	g.players.Reset(g.levels.Current(), g.levels.CurrentFrame())
	gx, gy := g.players.GaiaFeet()
	g.world.Reset(g.levels.CurrentFrame(), gx, gy, keepParade, g.groundFunc())
	g.levelSeconds = 0
	g.celebrating = false
	g.treats = len(g.items)
	g.confetti.Clear()
	g.fx.Clear()
	g.camera = camera.Camera{}
	g.followCamera(1)
	return nil
}

func (g *Game) newGame() error {
	g.progress.Reset()
	g.sfx.StopMusic()
	return g.startLevel(level.CircusID, false)
}

func readInput() player.Input {
	pressed := ebiten.IsKeyPressed
	just := inpututil.IsKeyJustPressed
	return player.Input{
		Left:      pressed(ebiten.KeyArrowLeft) || pressed(ebiten.KeyA),
		Right:     pressed(ebiten.KeyArrowRight) || pressed(ebiten.KeyD),
		Up:        pressed(ebiten.KeyArrowUp) || pressed(ebiten.KeyW),
		Down:      pressed(ebiten.KeyArrowDown) || pressed(ebiten.KeyS),
		Jump:      just(ebiten.KeySpace),
		UpPressed: just(ebiten.KeyArrowUp) || just(ebiten.KeyW),
	}
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyF) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyM) {
		g.sfx.Muted = !g.sfx.Muted
		if g.sfx.Muted {
			g.sfx.StopMusic()
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.Key1) {
		return g.newGame()
	}
	if inpututil.IsKeyJustPressed(ebiten.Key2) {
		return g.startLevel(level.DoughnutID, true)
	}
	in := combineInput(g.input(), g.touch.read())
	g.levelSeconds += delta
	g.sinceCollect += delta
	g.starPop = max(0, g.starPop-delta*3)
	g.bunnyPop = max(0, g.bunnyPop-delta*3)
	g.fx.Update(delta)
	if g.fx.Arrived > 0 {
		g.starPop = 1
	}
	current := g.levels.Current()
	frame := g.levels.CurrentFrame()

	if g.celebrating {
		g.players.Idle(delta, current, frame)
		gx, gy := g.players.GaiaFeet()
		g.world.Update(delta, gx, gy, false, frame, g.groundFunc())
		g.confetti.Update(delta, g.width, g.height)
		g.celebrateFor += delta
		g.fireworkIn -= delta
		if g.fireworkIn <= 0 && g.celebrateFor > 0.4 {
			g.fireworkIn = fireworkSeconds
			x, y := g.camera.ScreenToWorld(160+rand.Float64()*float64(g.width-320), 110+rand.Float64()*240)
			g.fx.Firework(x, y)
			g.sfx.Play(sfx.Pop)
		}
		g.followCamera(delta)
		return g.advanceAfterCelebration(in)
	}

	events := g.players.Update(delta, in, current, frame)
	g.playerEffects(events)
	gx, gy := g.players.GaiaFeet()
	// Glitter in her wake while she soars up from a spring or a double jump.
	if _, vy := g.players.GaiaVelocity(); g.players.GaiaAirborne() && vy < -450 {
		g.trailIn -= delta
		if g.trailIn <= 0 {
			g.trailIn = 0.03
			g.fx.Trail(gx, gy-player.BodyHeight/2)
		}
	}
	for _, e := range g.world.Update(delta, gx, gy, g.players.GaiaAirborne(), frame, g.groundFunc()) {
		g.worldEffect(e)
	}
	gaia := progress.GaiaRect(gx, gy)
	placements := frame.Placements
	for _, index := range g.progress.CollectItems(g.levels.CurrentID(), g.items, gaia) {
		g.collected(placements[index])
	}
	if progress.ReachedFinishRects(g.finishes, gaia) {
		g.finish()
	}
	g.followCamera(delta)
	return nil
}

// groundFunc lets bunnies land on the same surfaces as Gaia.
func (g *Game) groundFunc() func(x, y float64) float64 {
	current, frame := g.levels.Current(), g.levels.CurrentFrame()
	return func(x, y float64) float64 {
		return g.players.SurfaceBelow(x, y, world.FootHalfWidth, current, frame)
	}
}

func (g *Game) playerEffects(e player.Events) {
	if e.Jumped {
		gx, gy := g.players.GaiaFeet()
		g.fx.Dust(gx, gy, 4)
		g.sfx.Play(sfx.Jump)
	}
	if e.DoubleJumped {
		gx, gy := g.players.GaiaFeet()
		g.fx.Ring(gx, gy-10, 60, white)
		g.fx.Sparkles(gx, gy, 8, 200)
		g.sfx.Play(sfx.DoubleJump)
	}
	if e.Stepped {
		gx, gy := g.players.GaiaFeet()
		g.fx.Dust(gx, gy, 2)
	}
	if e.Landed {
		g.fx.Dust(e.LandX, e.LandY, 6+int(e.LandSpeed/150))
		g.sfx.Play(sfx.Land)
		if e.LandSpeed > 950 {
			g.fx.Shake(min(7, e.LandSpeed/180))
		}
	}
	for _, b := range e.Bounces {
		g.world.Bounced(b.Index)
		g.fx.Sparkles(b.X, b.Y, 14, 300)
		if b.Gaia {
			g.fx.Ring(b.X, b.Y, 90, gold)
			g.fx.Shake(4)
			g.sfx.Play(sfx.Boing)
		}
	}
}

func (g *Game) worldEffect(e world.Event) {
	switch e.Kind {
	case world.NewFriend:
		g.fx.Hearts(e.X, e.Y, 6)
		g.fx.Popup(e.X, e.Y-40, "חבר חדש!", true, pink, 38)
		g.sfx.Play(sfx.Bunny)
		g.bunnyPop = 1
	case world.ThroughHoop:
		g.fx.Sparkles(e.X, e.Y, 28, 420)
		g.sfx.Play(sfx.Hoop)
		if e.Bonus > 0 {
			g.progress.Stars += e.Bonus
			g.starPop = 1
			g.fx.Popup(e.X, e.Y-60, "וואו!", true, gold, 54)
			g.fx.Popup(e.X, e.Y+10, "+"+strconv.Itoa(e.Bonus), false, white, 40)
		}
	}
}

// collected celebrates a picked-up treat: chime, sparkles, "+1", and the
// treat flies up into the counter.
func (g *Game) collected(p level.Placement) {
	if g.sinceCollect > comboWindow {
		g.combo = 0
	}
	g.sinceCollect = 0
	g.sfx.Collect(g.combo)
	g.combo++
	cheer := g.combo%comboEvery == 0
	sprite, ok := g.catalog.Sprite(p.AssetID)
	if !ok {
		return
	}
	b := sprite.Image.Bounds()
	cx := p.X + float64(b.Dx())*p.Scale/2
	cy := p.Y + float64(b.Dy())*p.Scale/2
	g.fx.Sparkles(cx, cy, 12, 240)
	g.fx.Ring(cx, cy, 46, gold)
	g.fx.Popup(cx, cy-30, "+1", false, white, 36)
	if cheer {
		g.fx.Popup(cx, cy-90, "רצף של "+strconv.Itoa(g.combo)+"!", true, pink, 44)
		g.fx.Sparkles(cx, cy, 20, 380)
		g.sfx.Play(sfx.Pop)
	}
	sx, sy := g.camera.WorldToScreen(cx, cy)
	g.fx.Fly(sprite.Image, sx, sy, 54, 46, p.Scale)
}

func (g *Game) finish() {
	g.celebrating = true
	g.celebrateFor = 0
	g.fireworkIn = 0
	g.confetti.Burst(g.width, 160)
	g.world.Celebrate()
	gx, gy := g.players.GaiaFeet()
	g.fx.Sparkles(gx, gy-60, 40, 520)
	if g.levels.CurrentID() == level.DoughnutID {
		g.sfx.Play(sfx.Birthday)
	} else {
		g.sfx.Play(sfx.Fanfare)
	}
}

// advanceAfterCelebration moves Circus -> Doughnut; after the final cake
// celebration, Space or Enter starts the adventure again.
func (g *Game) advanceAfterCelebration(in player.Input) error {
	if g.celebrateFor < celebrationSeconds {
		return nil
	}
	if g.levels.CurrentID() == level.CircusID {
		return g.startLevel(level.DoughnutID, true)
	}
	if in.Jump || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		return g.newGame()
	}
	return nil
}

func (g *Game) followCamera(dt float64) {
	gaiaX, gaiaY := g.players.GaiaPosition()
	lookAhead := 140.0
	if g.players.GaiaFacingLeft() {
		lookAhead = -140
	}
	g.camera.Approach(gaiaX, gaiaY, lookAhead, g.width, g.height, g.levels.Current().Width, g.levels.Current().Height, dt)
}

func (g *Game) Draw(screen *ebiten.Image) {
	current := g.levels.Current()
	frame := g.levels.CurrentFrame()
	view := g.camera
	sx, sy := g.fx.ShakeOffset()
	view.X += sx
	view.Y += sy
	g.renderer.Draw(screen, frame, view, g.players.Clock(), g.progress.Hidden(g.levels.CurrentID()), g.world.Decorate)
	g.world.Draw(screen, view)
	g.players.Draw(screen, view, current, frame)
	g.fx.Draw(screen, view, g.drawText)
	g.drawOverlay(screen)
}

func (g *Game) drawText(screen *ebiten.Image, s string, x, y, size, alpha, scale float64, rtl bool, tint color.Color) {
	g.hud.Text(screen, s, x, y, hud.Style{Size: size, Fill: tint, NoOutline: true, RTL: rtl, Alpha: alpha, Scale: scale})
}

func (g *Game) drawOverlay(screen *ebiten.Image) {
	var star *ebiten.Image
	if sprite, ok := g.catalog.Sprite("circus/star"); ok {
		star = sprite.Image
	}
	g.hud.DrawCounters(screen, []hud.Counter{
		{Icon: star, Value: strconv.Itoa(g.progress.Stars), Pop: g.starPop},
		{Icon: g.world.BunnyImage(), Value: strconv.Itoa(g.world.Friends()), Pop: g.bunnyPop},
	})
	cx := float64(g.width) / 2
	if !g.celebrating {
		g.drawJourney(screen)
	}
	if g.levelSeconds < titleSeconds && !g.celebrating {
		t := g.levelSeconds
		alpha := min(1, (titleSeconds-t)/0.5)
		g.hud.Text(screen, levelTitles[g.levels.CurrentID()], cx, 160, hud.Style{
			Size: 110, Fill: gold, RTL: true,
			Scale: backOut(min(1, t/0.6)) * (1 + 0.02*math.Sin(t*6)),
			Alpha: alpha,
		})
		if t > 0.3 {
			g.hud.Text(screen, levelNumbers[g.levels.CurrentID()], cx, 245, hud.Style{
				Size: 44, Fill: white, RTL: true, Scale: backOut(min(1, (t-0.3)/0.5)), Alpha: alpha,
			})
		}
	}
	if g.levelSeconds < hintSeconds && !g.celebrating && g.levels.CurrentID() == level.CircusID && g.progress.Stars == 0 {
		alpha := min(1, (hintSeconds-g.levelSeconds)/0.8, g.levelSeconds/0.8)
		g.hud.Text(screen, "חיצים או גרירה – ללכת   ·   רווח/מגע – לקפוץ   ·   למעלה/למטה – לטפס", cx, float64(g.height)-46,
			hud.Style{Size: 30, Fill: white, RTL: true, Alpha: alpha})
	}
	if g.celebrating {
		g.confetti.Draw(screen, g.hud.Pixel())
		message := "כל הכבוד גאיה!"
		final := g.levels.CurrentID() == level.DoughnutID
		if final {
			message = "יום הולדת שמח גאיה!"
		}
		t := g.celebrateFor
		g.hud.Text(screen, message, cx, float64(g.height)/2-60, hud.Style{
			Size: 104, Fill: gold, RTL: true,
			Scale: backOut(min(1, t/0.6)) * (1 + 0.03*math.Sin(t*4)),
		})
		if t > 1 {
			got := len(g.progress.Hidden(g.levels.CurrentID()))
			tally := "אספת " + strconv.Itoa(got) + " מתוך " + strconv.Itoa(g.treats) + " ממתקים"
			if got >= g.treats {
				tally = "אספת את כל הממתקים!"
			}
			g.hud.Text(screen, tally, cx, float64(g.height)/2+40, hud.Style{
				Size: 46, Fill: pink, RTL: true, Scale: backOut(min(1, (t-1)/0.5)),
			})
		}
		if final && t > 2 {
			g.hud.Text(screen, "רווח/מגע – משחקים שוב", cx, float64(g.height)/2+115, hud.Style{
				Size: 40, Fill: white, RTL: true, Alpha: min(1, (t-2)/0.5),
			})
		}
	}
}

// drawJourney draws the progress bar toward the level's finish prop.
func (g *Game) drawJourney(screen *ebiten.Image) {
	gx, _ := g.players.GaiaFeet()
	const startX = 220.0
	fraction := (gx - startX) / max(1, g.finishX-startX)
	pulse := 0.0
	if fraction > 0.85 {
		pulse = 0.5 + 0.5*math.Sin(g.levelSeconds*8)
	}
	g.hud.DrawProgress(screen, fraction, g.gaiaIcon, g.finishImage, pulse)
}

// backOut overshoots a little then settles: a playful pop-in.
func backOut(t float64) float64 {
	const c = 1.9
	t--
	return 1 + (c+1)*t*t*t + c*t*t
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func RunGame() {
	game, err := NewGame()
	if err != nil {
		log.Fatal(err)
	}
	ebiten.SetWindowSize(game.width, game.height)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle("Gaia")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
