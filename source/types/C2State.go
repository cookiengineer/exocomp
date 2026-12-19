package types

type C2State struct {
	Implants    map[string]C2Implant          `json:"implants"`
	Tasks       map[string]C2Task             `json:"tasks"`
	Listeners   map[string]C2Listener         `json:"listeners"`
	Persistence map[string]C2PersistenceEntry `json:"persistence"`
	Audit       []C2AuditEvent                `json:"audit"`
}
