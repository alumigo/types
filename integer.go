package types

type Primitive interface {
	Number | ~bool | ~string | ~rune
}
