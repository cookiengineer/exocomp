package types

type SampleDetectionFormat string

const (
	SampleDetectionFormatYARA  SampleDetectionFormat = "yara"
	SampleDetectionFormatSigma SampleDetectionFormat = "sigma"
	SampleDetectionFormatOther SampleDetectionFormat = "other"
)

func (format SampleDetectionFormat) IsValid() bool {

	switch format {

	case SampleDetectionFormatYARA,
		SampleDetectionFormatSigma,
		SampleDetectionFormatOther:
		return true

	default:
		return false

	}

}
