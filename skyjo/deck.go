package skyjo

import "math/rand"

type Deck struct {
	cards []*Card
}

func (d *Deck) Peek() *Card {
	return d.cards[len(d.cards)-1]
}

func (d *Deck) Pop() (card *Card) {
	if d.Empty() {
		return nil
	}
	card = d.cards[len(d.cards)-1]
	d.cards = d.cards[:len(d.cards)-1]
	return
}

func (d *Deck) Push(card *Card) {
	d.cards = append(d.cards, card)
}

func (d *Deck) Len() int {
	return len(d.cards)
}

func (d *Deck) Shuffle() {
	rand.Shuffle(len(d.cards), func(i, j int) {
		d.cards[i], d.cards[j] = d.cards[j], d.cards[i]
	})
}

func (d *Deck) Empty() bool {
	return len(d.cards) == 0
}

func NewStandardDeck() (deck *Deck) {
	deck = &Deck{}
	for range 5 {
		deck.Push(new(Card{-2}))
	}
	for range 10 {
		deck.Push(new(Card{-1}))
	}
	for range 15 {
		deck.Push(new(Card{0}))
	}
	for n := 1; n <= 12; n++ {
		for range 10 {
			deck.Push(new(Card{n}))
		}
	}
	deck.Shuffle()
	return
}

func NewEmptyDeck() (deck *Deck) {
	deck = &Deck{}
	return
}
