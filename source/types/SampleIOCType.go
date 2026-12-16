package types

type SampleIOCType string

const (
	SampleIOCTypeSHA256      SampleIOCType = "sha256"
	SampleIOCTypeMD5         SampleIOCType = "md5"
	SampleIOCTypeSHA1        SampleIOCType = "sha1"
	SampleIOCTypeDomain      SampleIOCType = "domain"
	SampleIOCTypeIPv4        SampleIOCType = "ipv4"
	SampleIOCTypeIPv6        SampleIOCType = "ipv6"
	SampleIOCTypeURL         SampleIOCType = "url"
	SampleIOCTypeURI         SampleIOCType = "uri"
	SampleIOCTypePath        SampleIOCType = "path"
	SampleIOCTypeFilename    SampleIOCType = "filename"
	SampleIOCTypeMutex       SampleIOCType = "mutex"
	SampleIOCTypeRegistryKey SampleIOCType = "registry_key"
	SampleIOCTypeUserAgent   SampleIOCType = "user_agent"
	SampleIOCTypeEmail       SampleIOCType = "email"
	SampleIOCTypeCertificate SampleIOCType = "certificate"
	SampleIOCTypeOther       SampleIOCType = "other"
)

func (ioc_type SampleIOCType) IsValid() bool {

	switch ioc_type {

	case SampleIOCTypeSHA256,
		SampleIOCTypeMD5,
		SampleIOCTypeSHA1,
		SampleIOCTypeDomain,
		SampleIOCTypeIPv4,
		SampleIOCTypeIPv6,
		SampleIOCTypeURL,
		SampleIOCTypeURI,
		SampleIOCTypePath,
		SampleIOCTypeFilename,
		SampleIOCTypeMutex,
		SampleIOCTypeRegistryKey,
		SampleIOCTypeUserAgent,
		SampleIOCTypeEmail,
		SampleIOCTypeCertificate,
		SampleIOCTypeOther:
		return true

	default:
		return false

	}

}
