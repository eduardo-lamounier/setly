package syntax

type Pattern interface {
	aPattern()

	Locatable
}

type pattern struct {
	Located
}

func (p pattern) aPattern() {}

type IDPattern struct {
	pattern

	Name Token
}

////////////////////////////////////////////////////////////////////////////////

func newPattern(loc Location) pattern {
	return pattern{
		Located: NewLocated(loc),
	}
}

func NewIDPattern(name Token) IDPattern {
	return IDPattern{
		pattern: newPattern(name.Location()),

		Name: name,
	}
}
