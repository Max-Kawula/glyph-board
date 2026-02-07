// RANDOM IDEA INCEPTION
// RenderMesh is the Mesh yeah?
// we should have other ENHANCED canvas types for things:
//  - Text bubbles
//  - FX (lights, fog, color math)
package main

// MAJOR QUESTION:
// Should global variables exist in this context?
// i.e. unit lists, object lists and stuff? or do i just thread it through?

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	cnvs "glyph-forge/canvas"
	"log"
	//"errors"
)

const (
	StateNull = iota
	StateEnd
	StateMenu
	StateOverworld
	StateBattle
)

type GameState struct {
	State int
	Input [8]int
	RenderMesh GlyphMesh
	Background cnvs.Canvas
	Dialogue cnvs.Canvas
	WorldMap TileMap
	Units []Unit
}

func GameInitialize(width, height int, brushNo int) (game GameState, err error) {
	game.State = StateMenu

	game.RenderMesh.Cnvs.Width = width
	game.RenderMesh.Cnvs.Height = height
	game.RenderMesh.Cnvs.CellCount = width*height
	game.RenderMesh.Cnvs.Brsh = &cnvs.BrushPreset[brushNo]
	game.RenderMesh.Cnvs.Initialize()
	err = game.RenderMesh.Cnvs.Validate(true)
	err = game.RenderMesh.UploadCanvas()
	if err != nil {
		return
	}

	game.Units = make([]Unit, 2)
	return
}

func GameStateSelect(game *GameState) {
	// clear the canvas
	game.RenderMesh.Cnvs.ClearUv(0)
	game.RenderMesh.Cnvs.ClearColor([4]uint8{255,255,255,255}, 0)
	game.RenderMesh.Cnvs.ClearColor([4]uint8{  0,  0,  0,255}, 1)

	// gather input
	game.Input = KeyQueue()
	
	// branch to game loop
	switch game.State {
	case StateMenu:
		GameMenu(game)
	case StateOverworld:
		GameOverworld(game)
	case StateEnd:
		GameEnd(game)
		return
	default:
		log.Println("Warning: Invalid game state. Exiting...")
		GameEnd(game)
		return
	}

	// render shit
	GameRender(game)
	return
}

// unload any assets that are GPU related, end opengl context after
func GameEnd(game *GameState) {
	// TODO closing animation/confirmation window?
	game.RenderMesh.Unload()
	rl.CloseWindow()
}

func GameMenu(game *GameState) {
	// anchorX, anchorY := c.Width/3, c.Height/3
	c := &game.RenderMesh.Cnvs
	cursorX, cursorY := c.Width/3, c.Height/3

	// gather input
	for _, key := range game.Input {
		switch key {
		case rl.KeyOne:
			game.State = StateOverworld
			return
		case rl.KeyTwo:
			game.State = StateEnd
			return
		default:
			break
		}
	}

	// draw options
	// down the line, create a text box object to be sent to render queue?
	c.WriteText("Select option:", cursorX, cursorY)
	c.WriteText("1) New game", cursorX+4, cursorY+1)
	c.WriteText("2) Exit game", cursorX+4, cursorY+2)
}

func GameOverworld(game *GameState) {
	seed := int(rl.GetRandomValue(0, 1023))
	player := &game.Units[UnitPlayer]
	movX, movY := MovementDir(game.Input)
	player.MoveAndCollide(movX, movY, &game.WorldMap)

	for i, _ := range game.Units[1:] {
		game.Units[i+1].NpcMeander(seed, &game.WorldMap)//FIXME implement?!!!?!!
	}
}
	
func GameBattle() {}

func GameRender(game *GameState) {
	// render parts of game if active?
	if game.State == StateOverworld {
		cnvs.CanvasCopy(game.Background, game.RenderMesh.Cnvs, 0, 0)
		for _, u := range game.Units {
			game.RenderMesh.DrawUnit(u)
		}
	}
	game.RenderMesh.UpdateAttribute()
	rl.BeginDrawing()
		rl.ClearBackground(rl.DarkGray)
		DrawGlyphMesh(game.RenderMesh)
	rl.EndDrawing()
}
