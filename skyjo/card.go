package skyjo

type Card struct {
	value int
}

func (c Card) Value() int {
	return c.value
}
