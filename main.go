package main

import (
	"hot-reload-engine/internal/Controller"
)

func main() {
	engine := Controller.NewHotReloader()
	engine.Start()
}
