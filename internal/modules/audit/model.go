// Package audit provides append-only audit logging for security-sensitive operations.
package audit

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Status values persisted on audit log rows.
const (
	StatusSuccess = "success"
	StatusFailure = "failure"
)

// Resource names used in audit entries.
const (
	ResourceAuth       = "auth"
	ResourceUser       = "user"
	ResourceRole       = "role"
	ResourcePermission = "permission"
	ResourceProvince   = "province"
)

// Action identifiers for audited operations.
const (
	ActionAuthRegister       = "auth.register"
	ActionAuthLogin          = "auth.login"
	ActionAuthLogout         = "auth.logout"
	ActionAuthRefresh        = "auth.refresh"
	ActionAuthChangePassword = "auth.change_password"
	ActionAuthRevokeSession  = "auth.revoke_session"
	ActionUsersCreate        = "users.create"
	ActionUsersUpdate        = "users.update"
	ActionUsersDelete        = "users.delete"
	ActionUsersAssignRole    = "users.assign_role"
	ActionUsersRevokeRole    = "users.revoke_role"
	ActionRolesCreate        = "roles.create"
	ActionRolesUpdate        = "roles.update"
	ActionRolesDelete        = "roles.delete"
	ActionRolesAssignPerm    = "roles.assign_permission"
	ActionRolesRevokePerm    = "roles.revoke_permission"
	ActionPermissionsCreate  = "permissions.create"
	ActionPermissionsUpdate  = "permissions.update"
	ActionPermissionsDelete  = "permissions.delete"
	ActionProvincesCreate    = "provinces.create"
	ActionProvincesUpdate    = "provinces.update"
	ActionProvincesDelete    = "provinces.delete"
)

// Entry is the write payload for Recorder.Record.
type Entry struct {
	ActorID    *uuid.UUID
	Action     string
	Resource   string
	ResourceID *uuid.UUID
	Status     string
	Metadata   map[string]any
}

// Log is the persisted audit domain entity (append-only).
type Log struct {
	ID         uuid.UUID
	ActorID    *uuid.UUID
	Action     string
	Resource   string
	ResourceID *uuid.UUID
	Status     string
	IPAddress  *string
	UserAgent  *string
	RequestID  *string
	Metadata   json.RawMessage
	CreatedAt  time.Time
}

// ListFilters carries optional filters for listing audit logs.
type ListFilters struct {
	ActorID    *uuid.UUID
	Action     *string
	Resource   *string
	ResourceID *uuid.UUID
	Status     *string
	From       *time.Time
	To         *time.Time
}
