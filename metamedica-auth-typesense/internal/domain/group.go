package domain

type Group struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	TenantID    string   `json:"tenant_id"`
	UserIDs     []string `json:"user_ids,omitempty"`
}

type GroupEventDetail struct {
	Group Group `json:"group"`
}

type GroupDeletedEventDetail struct {
	GroupID  string `json:"group_id"`
	TenantID string `json:"tenant_id"`
}
