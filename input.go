package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

func KeyQueue() (keys [8]int) {
	for i, _ := range keys {
		keys[i] = int(rl.GetKeyPressed())
	}
	return
}

func MovementDir(keys [8]int) (x, y int) {
	for _, key := range keys {
		var keySet bool
		if keySet {
			return
		}
		switch key {
		case rl.KeyD:
			x = 1
			keySet = true
		case rl.KeyA:
			x = -1
			keySet = true
		case rl.KeyS:
			y = 1
			keySet = true
		case rl.KeyW:
			y = -1
			keySet = true
		default:
			continue
		}
	}
	return
}
