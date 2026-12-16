package types

type SampleConfigurationCategory string

const (
	SampleConfigurationCategoryConfig   SampleConfigurationCategory = "config"
	SampleConfigurationCategoryC2       SampleConfigurationCategory = "c2"
	SampleConfigurationCategoryProtocol SampleConfigurationCategory = "protocol"
	SampleConfigurationCategoryCrypto   SampleConfigurationCategory = "crypto"
	SampleConfigurationCategoryOther    SampleConfigurationCategory = "other"
)

func (category SampleConfigurationCategory) IsValid() bool {

	switch category {

	case SampleConfigurationCategoryConfig,
		SampleConfigurationCategoryC2,
		SampleConfigurationCategoryProtocol,
		SampleConfigurationCategoryCrypto,
		SampleConfigurationCategoryOther:
		return true

	default:
		return false

	}

}
