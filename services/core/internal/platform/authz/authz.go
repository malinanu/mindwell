package authz

import (
	"strings"

	"github.com/google/uuid"
)

type Role string

const (
	RoleClient              Role = "client"
	RolePractitioner        Role = "practitioner"
	RoleInterpreter         Role = "interpreter"
	RoleClinicalSupervisor  Role = "clinical_supervisor"
	RoleVerificationOfficer Role = "verification_officer"
	RoleOpsAdmin            Role = "ops_admin"
	RoleFinanceAdmin        Role = "finance_admin"
	RoleOrgAdmin            Role = "org_admin"
	RoleSuperAdmin          Role = "super_admin"
)

// AllRoles lists all nine roles defined in the MindWell specification.
var AllRoles = []Role{
	RoleClient,
	RolePractitioner,
	RoleInterpreter,
	RoleClinicalSupervisor,
	RoleVerificationOfficer,
	RoleOpsAdmin,
	RoleFinanceAdmin,
	RoleOrgAdmin,
	RoleSuperAdmin,
}

// Actor represents the authenticated caller and their active session role.
type Actor struct {
	UserID      uuid.UUID
	ActiveRole  Role
	ScopeOrgID  uuid.UUID
	MFAVerified bool
}

// RequiresMFA returns true for every non-client role.
func (r Role) RequiresMFA() bool {
	return r != RoleClient
}

// HasStaffMFA returns true if the actor satisfies MFA requirements for their active role.
func (a Actor) HasStaffMFA() bool {
	if a.UserID == uuid.Nil {
		return false
	}
	if a.ActiveRole.RequiresMFA() && !a.MFAVerified {
		return false
	}
	return true
}

// CanReadNotes enforces clinical note read access:
// treating practitioner, assigned clinical supervisor, or super_admin with break-glass.
// Clients, interpreters, verification officers, ops/finance/org admins are always refused.
func CanReadNotes(actor Actor, treatingPractitionerID uuid.UUID, isAssignedSupervisor, breakGlassActive bool) bool {
	if !actor.HasStaffMFA() {
		return false
	}
	switch actor.ActiveRole {
	case RolePractitioner:
		return actor.UserID == treatingPractitionerID
	case RoleClinicalSupervisor:
		return isAssignedSupervisor
	case RoleSuperAdmin:
		return breakGlassActive
	default:
		return false
	}
}

// CanWriteNotes allows only the treating practitioner to author/sign/amend notes.
// Supervisors can read supervisees' notes but cannot edit them.
func CanWriteNotes(actor Actor, treatingPractitionerID uuid.UUID) bool {
	if !actor.HasStaffMFA() {
		return false
	}
	return actor.ActiveRole == RolePractitioner && actor.UserID == treatingPractitionerID
}

// CanReadMessages enforces room message access:
// assigned client, assigned practitioner, or super_admin with break-glass.
func CanReadMessages(actor Actor, clientID, practitionerID uuid.UUID, breakGlassActive bool) bool {
	if !actor.HasStaffMFA() {
		return false
	}
	switch actor.ActiveRole {
	case RoleClient:
		return actor.UserID == clientID
	case RolePractitioner:
		return actor.UserID == practitionerID
	case RoleSuperAdmin:
		return breakGlassActive
	default:
		return false
	}
}

// CanJoinCall allows the booked client, treating practitioner, or booked interpreter.
func CanJoinCall(actor Actor, clientID, practitionerID, interpreterID uuid.UUID) bool {
	if !actor.HasStaffMFA() {
		return false
	}
	switch actor.ActiveRole {
	case RoleClient:
		return actor.UserID == clientID
	case RolePractitioner:
		return actor.UserID == practitionerID
	case RoleInterpreter:
		return interpreterID != uuid.Nil && actor.UserID == interpreterID
	default:
		return false
	}
}

// CanAcceptHighRiskClient enforces that non-clinical practitioners cannot accept Level 2 or 3 clients.
func CanAcceptHighRiskClient(actor Actor, isClinicalPractitioner bool, riskLevel int) bool {
	if !actor.HasStaffMFA() || actor.ActiveRole != RolePractitioner {
		return false
	}
	if riskLevel >= 2 && !isClinicalPractitioner {
		return false
	}
	return true
}

// CanVerifyPractitioner allows verification officers and super admins.
func CanVerifyPractitioner(actor Actor) bool {
	if !actor.HasStaffMFA() {
		return false
	}
	return actor.ActiveRole == RoleVerificationOfficer || actor.ActiveRole == RoleSuperAdmin
}

// CanManageOps allows ops admins and super admins (metadata/tickets/reassignment, never clinical content).
func CanManageOps(actor Actor) bool {
	if !actor.HasStaffMFA() {
		return false
	}
	return actor.ActiveRole == RoleOpsAdmin || actor.ActiveRole == RoleSuperAdmin
}

// CanManageBilling allows finance admins and super admins.
func CanManageBilling(actor Actor) bool {
	if !actor.HasStaffMFA() {
		return false
	}
	return actor.ActiveRole == RoleFinanceAdmin || actor.ActiveRole == RoleSuperAdmin
}

// CanViewOrgUtilisation allows org admins for their own org (and super admins) when cohort >= 10.
func CanViewOrgUtilisation(actor Actor, orgID uuid.UUID, cohortSize int) bool {
	if !actor.HasStaffMFA() || cohortSize < 10 {
		return false
	}
	if actor.ActiveRole == RoleSuperAdmin {
		return true
	}
	return actor.ActiveRole == RoleOrgAdmin && actor.ScopeOrgID != uuid.Nil && actor.ScopeOrgID == orgID
}

// CanBreakGlass allows super_admin with MFA and a non-empty written reason.
func CanBreakGlass(actor Actor, reason string) bool {
	if !actor.HasStaffMFA() {
		return false
	}
	return actor.ActiveRole == RoleSuperAdmin && strings.TrimSpace(reason) != ""
}
