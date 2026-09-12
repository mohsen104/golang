package audit

import (
	"encoding/json"
	"time"

	"github.com/yourorg/my-golang/pkg/pagination"
)

// ListAuditLogsRequest is the query-parameter payload for GET /audit-logs.
type ListAuditLogsRequest struct {
	pagination.Request
	ActorID    string `form:"actor_id"`
	Action     string `form:"action"`
	Resource   string `form:"resource"`
	ResourceID string `form:"resource_id"`
	Status     string `form:"status"`
	From       string `form:"from"`
	To         string `form:"to"`
} //	@name	ListAuditLogsRequest

// AuditLogResponse is the public representation of an audit log entry.
type AuditLogResponse struct {
	ID         string         `json:"id"`
	ActorID    *string        `json:"actor_id"`
	Action     string         `json:"action"`
	Resource   string         `json:"resource"`
	ResourceID *string        `json:"resource_id"`
	Status     string         `json:"status"`
	IPAddress  *string        `json:"ip_address"`
	UserAgent  *string        `json:"user_agent"`
	RequestID  *string        `json:"request_id"`
	Metadata   map[string]any `json:"metadata"`
	CreatedAt  time.Time      `json:"created_at"`
} //	@name	AuditLogResponse

// ToAuditLogResponse converts a domain Log into its API representation.
func ToAuditLogResponse(l Log) AuditLogResponse {
	var actorID *string
	if l.ActorID != nil {
		s := l.ActorID.String()
		actorID = &s
	}
	var resourceID *string
	if l.ResourceID != nil {
		s := l.ResourceID.String()
		resourceID = &s
	}
	metadata := map[string]any{}
	if len(l.Metadata) > 0 {
		_ = json.Unmarshal(l.Metadata, &metadata)
	}
	return AuditLogResponse{
		ID:         l.ID.String(),
		ActorID:    actorID,
		Action:     l.Action,
		Resource:   l.Resource,
		ResourceID: resourceID,
		Status:     l.Status,
		IPAddress:  l.IPAddress,
		UserAgent:  l.UserAgent,
		RequestID:  l.RequestID,
		Metadata:   metadata,
		CreatedAt:  l.CreatedAt,
	}
}

// ToAuditLogResponseList converts a slice of Logs into API responses.
func ToAuditLogResponseList(logs []Log) []AuditLogResponse {
	out := make([]AuditLogResponse, 0, len(logs))
	for _, l := range logs {
		out = append(out, ToAuditLogResponse(l))
	}
	return out
}

// AuditLogListResponse is the payload returned by GET /audit-logs.
type AuditLogListResponse = pagination.Result[AuditLogResponse] //	@name	AuditLogListResponse
