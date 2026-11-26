package types

type FactKind string

const (
	FactKindObservation FactKind = "observation"
	FactKindNegative    FactKind = "negative"
	FactKindConstraint  FactKind = "constraint"
	FactKindHypothesis  FactKind = "hypothesis"
	FactKindTooling     FactKind = "tooling"
	FactKindScope       FactKind = "scope"
)

func (kind FactKind) IsValid() bool {

	switch kind {

	case FactKindObservation:
		return true

	case FactKindNegative:
		return true

	case FactKindConstraint:
		return true

	case FactKindHypothesis:
		return true

	case FactKindTooling:
		return true

	case FactKindScope:
		return true

	default:
		return false

	}

}
