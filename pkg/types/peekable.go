package types

type Peekable[T any] struct {
	Items  []T
	Offset int
}

func Pable[T any](items []T) *Peekable[T] {
	return &Peekable[T]{Items: items}
}

func (pk *Peekable[T]) Peek() (T, bool) {
	var item T

	if pk.AtEnd() {
		return item, false
	}

	item = pk.Items[pk.Offset]
	return item, true
}

func (pk *Peekable[T]) PeekAt(offset int) (T, bool) {
	var item T

	if pk.Offset+offset >= len(pk.Items) {
		return item, false
	}

	item = pk.Items[pk.Offset+offset]
	return item, true
}

func (pk *Peekable[T]) Next() (T, bool) {
	item, ok := pk.Peek()
	pk.Offset++
	return item, ok
}

func (pk *Peekable[T]) AtEnd() bool {
	return pk.Offset >= len(pk.Items)
}
