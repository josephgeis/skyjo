package main

import (
	"fmt"
	"skyjo/skyjo"
)

func main() {
	game := skyjo.NewGame()

	p1 := game.AddPlayer()
	p2 := game.AddPlayer()

	fmt.Println(p1, p2)
}
