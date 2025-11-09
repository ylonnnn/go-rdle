package main

import (
	"wordle/wordle"
)

func main() {
	wordle.Start(wordle.Config.Length, wordle.Config.MaxGuessCount)
}
