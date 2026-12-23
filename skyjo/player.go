package skyjo

type Player struct {
	visibleBoard    [4][3]*Card
	obscuredBoard   [4][3]*Card
	canceledColumns [4]bool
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

// FlipCard Flips the card in position (i, j).
func (p *Player) FlipCard(i, j int) (card *Card) {
	if p.obscuredBoard[i][j] != nil {
		card, p.obscuredBoard[i][j] = p.obscuredBoard[i][j], nil
		p.visibleBoard[i][j] = card
	}
	return
}
