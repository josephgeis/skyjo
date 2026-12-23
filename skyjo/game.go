package skyjo

type Game struct {
	deck    *Deck
	discard *Deck
	players []*Player
}

func NewGame() *Game {
	game := &Game{}
	game.deck = NewStandardDeck()
	game.discard = NewEmptyDeck()
	return game
}

func (game *Game) AddPlayer() (player *Player) {
	player = new(Player)
	for i := range 4 {
		for j := range 3 {
			player.obscuredBoard[i][j] = game.deck.Pop()
		}
	}
	return
}
