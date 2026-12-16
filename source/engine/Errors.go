package engine

import "errors"

var ErrorContextLength = errors.New("context length exceeded")
var ErrorNothingToCompact = errors.New("nothing to compact")
