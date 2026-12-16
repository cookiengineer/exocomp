package types

type SampleBehaviorCategory string

const (
	SampleBehaviorCategoryExecution           SampleBehaviorCategory = "execution"
	SampleBehaviorCategoryPersistence         SampleBehaviorCategory = "persistence"
	SampleBehaviorCategoryPrivilegeEscalation SampleBehaviorCategory = "privilege_escalation"
	SampleBehaviorCategoryDefenseEvasion      SampleBehaviorCategory = "defense_evasion"
	SampleBehaviorCategoryCredentialAccess    SampleBehaviorCategory = "credential_access"
	SampleBehaviorCategoryDiscovery           SampleBehaviorCategory = "discovery"
	SampleBehaviorCategoryLateralMovement     SampleBehaviorCategory = "lateral_movement"
	SampleBehaviorCategoryCollection          SampleBehaviorCategory = "collection"
	SampleBehaviorCategoryCommandAndControl   SampleBehaviorCategory = "command_and_control"
	SampleBehaviorCategoryExfiltration        SampleBehaviorCategory = "exfiltration"
	SampleBehaviorCategoryImpact              SampleBehaviorCategory = "impact"
	SampleBehaviorCategoryPropagation         SampleBehaviorCategory = "propagation"
	SampleBehaviorCategoryAntiAnalysis        SampleBehaviorCategory = "anti_analysis"
	SampleBehaviorCategoryOther               SampleBehaviorCategory = "other"
)

func (category SampleBehaviorCategory) IsValid() bool {

	switch category {

	case SampleBehaviorCategoryExecution,
		SampleBehaviorCategoryPersistence,
		SampleBehaviorCategoryPrivilegeEscalation,
		SampleBehaviorCategoryDefenseEvasion,
		SampleBehaviorCategoryCredentialAccess,
		SampleBehaviorCategoryDiscovery,
		SampleBehaviorCategoryLateralMovement,
		SampleBehaviorCategoryCollection,
		SampleBehaviorCategoryCommandAndControl,
		SampleBehaviorCategoryExfiltration,
		SampleBehaviorCategoryImpact,
		SampleBehaviorCategoryPropagation,
		SampleBehaviorCategoryAntiAnalysis,
		SampleBehaviorCategoryOther:
		return true

	default:
		return false

	}

}
