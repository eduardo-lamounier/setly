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

type WildPattern struct{ pattern }

type TuplePattern struct {
	pattern

	Pats []Pattern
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

func NewWildPattern(loc Location) WildPattern {
	return WildPattern{
		pattern: newPattern(loc),
	}
}

func NewTuplePattern(pats []Pattern, loc Location) TuplePattern {
	return TuplePattern{
		pattern: newPattern(loc),

		Pats: pats,
	}
}
