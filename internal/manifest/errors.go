package manifest

import "fmt"

type ParseError struct {
	Line   int
	Reason string
}

func (e *ParseError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("linha %d: %s", e.Line, e.Reason)
	}

	return e.Reason
}
