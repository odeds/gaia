package game

import (
	"fmt"
	"log"

	"gaia.com/assets"
	"gaia.com/internal/camera"
	"gaia.com/internal/editor"
	"gaia.com/internal/level"
	"gaia.com/internal/player"
	"gaia.com/internal/scene"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Game struct {
	levels   *level.Manager
	players  *player.Players
	renderer *scene.Renderer
	editor   *editor.Editor
	camera   camera.Camera
	width    int
	height   int
}

func NewGame() (*Game, error) {
	catalog, err := assets.Load()
	if err != nil {
		return nil, fmt.Errorf("load game assets: %w", err)
	}
	levels, err := level.NewManager("levels", catalog.HasSprite)
	if err != nil {
		return nil, fmt.Errorf("load game levels: %w", err)
	}
	players, err := player.New(catalog)
	if err != nil {
		return nil, fmt.Errorf("initialize players: %w", err)
	}
	game := &Game{
		levels:   levels,
		players:  players,
		renderer: scene.NewRenderer(catalog),
		width:    1280,
		height:   720,
	}
	game.editor = editor.New(catalog, levels, &game.camera)
	return game, nil
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		g.editor.Toggle()
	}
	if g.editor.Active() {
		g.followCamera()
		return g.editor.Update(g.width, g.height)
	}
	if inpututil.IsKeyJustPressed(ebiten.Key1) {
		if err := g.levels.SelectLevel(level.CircusID); err != nil {
			return err
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.Key2) {
		if err := g.levels.SelectLevel(level.DoughnutID); err != nil {
			return err
		}
	}
	g.players.Update(1.0/60, g.levels.Current(), g.levels.CurrentFrame())
	g.followCamera()
	return nil
}

func (g *Game) followCamera() {
	gaiaX, gaiaY := g.players.GaiaPosition()
	viewportWidth := g.width
	if g.editor.Active() {
		viewportWidth = max(1, viewportWidth-g.editor.PanelWidth())
	}
	g.camera.Follow(gaiaX, gaiaY, viewportWidth, g.height, g.levels.Current().Width, g.levels.Current().Height)
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.renderer.Draw(screen, g.levels.CurrentFrame(), g.camera)
	g.players.Draw(screen, g.camera)
	if g.editor.Active() {
		g.editor.Draw(screen, g.width, g.height)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	g.width = max(1, outsideWidth)
	g.height = max(1, outsideHeight)
	return g.width, g.height
}

func RunGame() {
	game, err := NewGame()
	if err != nil {
		log.Fatal(err)
	}
	ebiten.SetWindowSize(game.width, game.height)
	ebiten.SetWindowTitle("Gaia")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
