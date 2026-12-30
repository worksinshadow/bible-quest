package api

import (
	bible_lib "bible-quest/src/lib"

	constellation "github.com/RyannKim327/constellation"
)

type Difficulty = bible_lib.Difficulty

const (
	DifficultyEasy   = difficultyEasy
	DifficultyMedium = difficultyMedium
	DifficultyHard   = difficultyHard
)

var Difficulties = difficulties

func ParseDifficulty(value string) (Difficulty, bool) {
	return parseDifficulty(value)
}

func RoundKey(level Difficulty, id string) string {
	return roundKey(level, id)
}

type CharacterNote = characterNote

func NextCharacter(level Difficulty) CharacterNote {
	return nextCharacter(level)
}

func QuizRoundHandler(r *constellation.Request, w constellation.Response) {
	quizRoundHandler(r, w)
}

func QuizCheckHandler(r *constellation.Request, w constellation.Response) {
	quizCheckHandler(r, w)
}

type QuizRoundData = quizRound

func QuizRoundByID(id string) (QuizRoundData, bool) {
	return quizRoundByKey(id)
}

type ShuffledDeck[T any] struct {
	inner *shuffledDeck[T]
}

func NewShuffledDeck[T any](items []T) *ShuffledDeck[T] {
	return &ShuffledDeck[T]{inner: newShuffledDeck(items)}
}

func (deck *ShuffledDeck[T]) Next() (T, bool) {
	return deck.inner.next()
}

func NormalizeAnswer(value string) string {
	return normalizeAnswer(value)
}

func OneWordRoundHandler(r *constellation.Request, w constellation.Response) {
	oneWordRoundHandler(r, w)
}

func OneWordCheckHandler(r *constellation.Request, w constellation.Response) {
	oneWordCheckHandler(r, w)
}

type OneWordRoundData = oneWordRound

func OneWordRoundByID(id string) (OneWordRoundData, bool) {
	return oneWordRoundByKey(id)
}

func GuessTheMistakePassageHandler(r *constellation.Request, w constellation.Response) {
	guessTheMistakePassage(r, w)
}

type WordFix = wordFix
type GameRound = gameRound

func BuildRound(item bible_lib.Passage, level Difficulty) GameRound {
	return buildRound(item, level)
}

func BuildRounds(passages []bible_lib.Passage, level Difficulty) []GameRound {
	return mistakeRoundsFrom(passages, level)
}

const CapAnswer = capAnswer

type CapOrScripturePayload = capOrScripturePayload
type CapOrScriptureRoundData = capOrScriptureRound

func CapOrScriptureRoundHandler(r *constellation.Request, w constellation.Response) {
	capOrScriptureRoundHandler(r, w)
}

func CapOrScriptureCheckHandler(r *constellation.Request, w constellation.Response) {
	capOrScriptureCheckHandler(r, w)
}

func CapOrScriptureRounds(level Difficulty) []CapOrScriptureRoundData {
	rounds, err := capOrScriptureRounds(level)
	if err != nil {
		return nil
	}
	return rounds
}

func CapOrScriptureRoundByID(id string) (CapOrScriptureRoundData, bool) {
	return capOrScriptureRoundByKey(id)
}

func CrosswordRoundHandler(r *constellation.Request, w constellation.Response) {
	crosswordRoundHandler(r, w)
}

func CrosswordCheckHandler(r *constellation.Request, w constellation.Response) {
	crosswordCheckHandler(r, w)
}

type CrosswordPuzzleData = crosswordPuzzle
type CrosswordRunData = crosswordRun

func CrosswordPuzzlesFor(level Difficulty) []CrosswordPuzzleData {
	puzzles, err := crosswordPuzzlesBuilt(level)
	if err != nil {
		return nil
	}
	return puzzles
}

func CrosswordPuzzleByID(id string) (CrosswordPuzzleData, bool) {
	return crosswordPuzzleByKey(id)
}

func WordHuntRoundHandler(r *constellation.Request, w constellation.Response) {
	wordHuntRoundHandler(r, w)
}

func WordHuntCheckHandler(r *constellation.Request, w constellation.Response) {
	wordHuntCheckHandler(r, w)
}

type WordHuntPuzzleData = wordHuntPuzzle
type WordHuntWordData = wordHuntWord

func WordHuntPuzzlesFor(level Difficulty) []WordHuntPuzzleData {
	puzzles, err := wordHuntPuzzlesBuilt(level)
	if err != nil {
		return nil
	}
	return puzzles
}

func WordHuntPuzzleByID(id string) (WordHuntPuzzleData, bool) {
	return wordHuntPuzzleByKey(id)
}

func AuthRegisterHandler(r *constellation.Request, w constellation.Response) {
	authRegisterHandler(r, w)
}

func AuthLoginHandler(r *constellation.Request, w constellation.Response) {
	authLoginHandler(r, w)
}

func AuthLogoutHandler(r *constellation.Request, w constellation.Response) {
	authLogoutHandler(r, w)
}

func AuthMeHandler(r *constellation.Request, w constellation.Response) {
	authMeHandler(r, w)
}

func ChangePasswordHandler(r *constellation.Request, w constellation.Response) {
	changePasswordHandler(r, w)
}

func AccountScoresHandler(r *constellation.Request, w constellation.Response) {
	accountScoresHandler(r, w)
}

func AdminAddQuizHandler(r *constellation.Request, w constellation.Response) {
	adminAddQuizHandler(r, w)
}

func AdminAddOneWordHandler(r *constellation.Request, w constellation.Response) {
	adminAddOneWordHandler(r, w)
}

func AdminAddPassageHandler(r *constellation.Request, w constellation.Response) {
	adminAddPassageHandler(r, w)
}

func AdminAddCapOrScriptureHandler(r *constellation.Request, w constellation.Response) {
	adminAddCapOrScriptureHandler(r, w)
}

func AdminAddWhoSaidHandler(r *constellation.Request, w constellation.Response) {
	adminAddWhoSaidHandler(r, w)
}

func AdminAddCrosswordHandler(r *constellation.Request, w constellation.Response) {
	adminAddCrosswordHandler(r, w)
}

func AdminAddWordHuntHandler(r *constellation.Request, w constellation.Response) {
	adminAddWordHuntHandler(r, w)
}
