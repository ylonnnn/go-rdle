package wordle

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"wordle/utils"
)

var wordSourcePath = "wordle/words.txt"
var dict map[string]int

type Wordle struct {
	dict    map[int][]string
	current string
}

func readWordSource() (map[string]int, error) {
	dict := make(map[string]int)

	bytes, err := os.ReadFile(wordSourcePath)
	if err != nil {
		return dict, err
	}

	var currentWord string
	for _, char := range bytes {
		if char != byte('\n') {
			currentWord += string(char)
			continue
		}

		currentWord = strings.Trim(currentWord, "\r\n")
		dict[currentWord] = len(currentWord)

		currentWord = ""
	}

	return dict, err
}

func CreateGame() (Wordle, error) {
	wordle := Wordle{}

	var err error
	dict, err = readWordSource()
	if err != nil {
		return wordle, err
	}

	wordleDict := make(map[int][]string, 16)
	for word, wordLen := range dict {
		words, ok := wordleDict[wordLen]
		if !ok {
			wordleDict[wordLen] = []string{}
			words = wordleDict[wordLen]
		}

		words = append(words, word)
		wordleDict[wordLen] = words
	}

	wordle.dict = wordleDict

	return wordle, nil
}

func (w *Wordle) RandomWord(length int) error {
	words, ok := w.dict[length]
	if !ok {
		return fmt.Errorf("cannot find a word with length %d", length)
	}

	w.current = words[rand.Intn(len(words))]
	return nil
}

func (w *Wordle) Guess(word string) bool {
	return w.current == word
}

type WordleCharComparisonResult struct {
	Char   byte
	Exists bool
	Exact  bool
}

func (w *Wordle) Compare(word string) []WordleCharComparisonResult {
	currLen := len(w.current)
	wordLen := len(word)

	result := make([]WordleCharComparisonResult, currLen)
	chars := make(map[byte]int, currLen)

	for i, r := range w.current {
		currRes := &result[i]

		char := byte(r)

		var wchar byte = ' '
		if i < wordLen {
			wchar = word[i]
		}

		if wchar == char {
			currRes.Exact = true
		} else {
			chars[char]++
		}

		currRes.Char = wchar
	}

	for i := range result {
		res := &result[i]
		if res.Exact {
			continue
		}

		var wchar byte = ' '
		if i < wordLen {
			wchar = word[i]
		}

		existing, ok := chars[wchar]
		if !ok || existing <= 0 {
			continue
		}

		chars[wchar]--
		res.Exists = true
	}

	return result
}

func (w *Wordle) SendInterface(history [][]WordleCharComparisonResult) {
	for _, comparison := range history {
		textLine := "\n\t| "

		for i, cRes := range comparison {
			var charColor string = ""
			if cRes.Exact {
				charColor = utils.BG_BRIGHT_GREEN + utils.BLACK
			} else if cRes.Exists {
				charColor = utils.BG_BRIGHT_YELLOW + utils.BLACK
			}

			textLine += charColor

			if cRes.Char == 0 {
				textLine += " "
			} else {
				textLine += string(cRes.Char)
			}

			textLine += utils.RESET

			if i != len(w.current)-1 {
				textLine += " | "
			}
		}

		textLine += " |"
		fmt.Printf("%s", textLine)
	}

	fmt.Println()
}

func (w *Wordle) Render(history [][]WordleCharComparisonResult) {
	fmt.Print("\033[H\033[2J") // Clear the screen

	fmt.Printf("\tWORDLE [%d Characters]\n", len(w.current))
	w.SendInterface(history)

}

func Start(length, maxGuesses int) {
	wordle, err := CreateGame()
	if err != nil {
		log.Printf("%s\n", err)
		return
	}

	for {
		err = wordle.RandomWord(length)
		if err != nil {
			log.Printf("%s\n", err)
			return
		}

		var guess string
		guessed := false
		history := make([][]WordleCharComparisonResult, maxGuesses)
		for i := range history {
			history[i] = make([]WordleCharComparisonResult, length)
		}

		for i := 0; i < maxGuesses && !guessed; {
			wordle.Render(history)

			fmt.Printf("Guess: ")
			fmt.Scanf("%s", &guess)

			if len(guess) != length {
				continue
			}

			_, ok := dict[guess]
			if !ok {
				continue
			}

			guessed = wordle.Guess(guess)

			history[i] = wordle.Compare(guess)
			i += 1
		}

		wordle.Render(history)
		fmt.Printf("\n\tWord: %s\n", wordle.current)

		fmt.Scanf("%d") // To wait for a procedural key
	}
}
