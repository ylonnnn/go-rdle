package wordle

type _Configuration struct {
	Length        int
	MaxGuessCount int
}

var Config = _Configuration{
	Length:        5,
	MaxGuessCount: 6,
}
