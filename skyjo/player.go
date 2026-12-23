package skyjo

import "fmt"

type Player struct {
	visibleBoard    [4][3]*Card
	obscuredBoard   [4][3]*Card
	canceledColumns [4]bool
}

// checkCoordinates Helper function that panics if coordinates (i, j) are invalid.
// A valid coordinate is 0 <= i < 4 and 0 <= j < 3.
func checkCoordinates(i, j int) {
	if !(0 <= i && i < 4 && 0 <= j && j < 4) {
		panic(fmt.Sprintf("Invalid coordinates: (%d, %d)", i, j))
	}
}

// Score Calculates the score for the player
func (p *Player) Score() (score int) {
	score = 0
	for i := range 4 {
		for j := range 3 {
			if p.visibleBoard[i][j] != nil {
				score += p.visibleBoard[i][j].Value()
			}
		}
	}
	return
}

// FlipCard Flips the card in position (i, j), returning it. Returns the card if already visible.
func (p *Player) FlipCard(i, j int) (card *Card) {
	checkCoordinates(i, j)
	if p.obscuredBoard[i][j] != nil {
		card, p.obscuredBoard[i][j] = p.obscuredBoard[i][j], nil
		p.visibleBoard[i][j] = card
	} else {
		card = p.visibleBoard[i][j]
	}
	return
}

// ReplaceCard Replaces the card in position (i, j), returning the old card.
func (p *Player) ReplaceCard(i, j int, newCard *Card) (oldCard *Card) {
	checkCoordinates(i, j)
	oldCard = p.FlipCard(i, j)
	p.visibleBoard[i][j] = newCard
	return
}
