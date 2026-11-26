package types

type Confidence string

const (
	ConfidenceObserved   Confidence = "observed"
	ConfidenceInferred   Confidence = "inferred"
	ConfidenceUnverified Confidence = "unverified"
)

func (confidence Confidence) IsValid() bool {

	switch confidence {

	case ConfidenceObserved:
		return true

	case ConfidenceInferred:
		return true

	case ConfidenceUnverified:
		return true

	default:
		return false

	}

}
