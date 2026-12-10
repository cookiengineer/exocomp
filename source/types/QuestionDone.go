package types

// QuestionDone is emitted by a child when a proxied human question expired
// without an answer, so the parent can clear its pending-question state.
type QuestionDone struct {
	ID string `json:"id"`
}
