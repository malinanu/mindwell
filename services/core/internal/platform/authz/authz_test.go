package authz_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
)

func TestCanReadNotesAllRoles(t *testing.T) {
	pracID := uuid.New()
	otherPracID := uuid.New()
	supID := uuid.New()
	clientID := uuid.New()

	cases := []struct {
		name         string
		actor        authz.Actor
		treatingPrac uuid.UUID
		isAssigned   bool
		breakGlass   bool
		want         bool
	}{
		{"client refused own notes", authz.Actor{UserID: clientID, ActiveRole: authz.RoleClient}, pracID, false, false, false},
		{"treating practitioner allowed", authz.Actor{UserID: pracID, ActiveRole: authz.RolePractitioner, MFAVerified: true}, pracID, false, false, true},
		{"unassigned practitioner refused", authz.Actor{UserID: otherPracID, ActiveRole: authz.RolePractitioner, MFAVerified: true}, pracID, false, false, false},
		{"practitioner without MFA refused", authz.Actor{UserID: pracID, ActiveRole: authz.RolePractitioner, MFAVerified: false}, pracID, false, false, false},
		{"interpreter refused", authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleInterpreter, MFAVerified: true}, pracID, false, false, false},
		{"assigned supervisor allowed", authz.Actor{UserID: supID, ActiveRole: authz.RoleClinicalSupervisor, MFAVerified: true}, pracID, true, false, true},
		{"unassigned supervisor refused", authz.Actor{UserID: supID, ActiveRole: authz.RoleClinicalSupervisor, MFAVerified: true}, pracID, false, false, false},
		{"verification officer refused", authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleVerificationOfficer, MFAVerified: true}, pracID, false, false, false},
		{"ops admin refused", authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleOpsAdmin, MFAVerified: true}, pracID, false, false, false},
		{"finance admin refused", authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleFinanceAdmin, MFAVerified: true}, pracID, false, false, false},
		{"org admin refused", authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleOrgAdmin, MFAVerified: true}, pracID, false, false, false},
		{"super admin without break-glass refused", authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleSuperAdmin, MFAVerified: true}, pracID, false, false, false},
		{"super admin with break-glass allowed", authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleSuperAdmin, MFAVerified: true}, pracID, false, true, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := authz.CanReadNotes(tc.actor, tc.treatingPrac, tc.isAssigned, tc.breakGlass)
			if got != tc.want {
				t.Fatalf("CanReadNotes() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCanWriteNotesSupervisorCannotEdit(t *testing.T) {
	pracID := uuid.New()
	if !authz.CanWriteNotes(authz.Actor{UserID: pracID, ActiveRole: authz.RolePractitioner, MFAVerified: true}, pracID) {
		t.Fatal("treating practitioner should be able to write notes")
	}
	if authz.CanWriteNotes(authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleClinicalSupervisor, MFAVerified: true}, pracID) {
		t.Fatal("supervisor must not edit practitioner notes")
	}
}

func TestCanReadMessagesAndJoinCall(t *testing.T) {
	clientID := uuid.New()
	pracID := uuid.New()
	interpID := uuid.New()

	interpActor := authz.Actor{UserID: interpID, ActiveRole: authz.RoleInterpreter, MFAVerified: true}
	if authz.CanReadMessages(interpActor, clientID, pracID, false) {
		t.Fatal("interpreter must not read chat history")
	}
	if !authz.CanJoinCall(interpActor, clientID, pracID, interpID) {
		t.Fatal("booked interpreter should join call")
	}
	if authz.CanJoinCall(interpActor, clientID, pracID, uuid.New()) {
		t.Fatal("unbooked interpreter must not join call")
	}
}

func TestHighRiskMatchingAndStaffPermissions(t *testing.T) {
	prac := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RolePractitioner, MFAVerified: true}
	if authz.CanAcceptHighRiskClient(prac, false, 2) {
		t.Fatal("non-clinical practitioner must not accept level 2 high-risk client")
	}
	if !authz.CanAcceptHighRiskClient(prac, true, 3) {
		t.Fatal("clinical practitioner should accept level 3 client")
	}

	orgID := uuid.New()
	orgAdmin := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleOrgAdmin, ScopeOrgID: orgID, MFAVerified: true}
	if authz.CanViewOrgUtilisation(orgAdmin, orgID, 9) {
		t.Fatal("cohort under 10 must be suppressed")
	}
	if !authz.CanViewOrgUtilisation(orgAdmin, orgID, 10) {
		t.Fatal("cohort >= 10 should be allowed for own org")
	}

	superAdmin := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleSuperAdmin, MFAVerified: true}
	if authz.CanBreakGlass(superAdmin, "   ") {
		t.Fatal("break-glass requires a written reason")
	}
	if !authz.CanBreakGlass(superAdmin, "Lawful court order #2026-41") {
		t.Fatal("super_admin with reason should be allowed break-glass")
	}

	for _, role := range authz.AllRoles {
		actor := authz.Actor{UserID: uuid.New(), ActiveRole: role, MFAVerified: true}
		if authz.CanVerifyPractitioner(actor) != (role == authz.RoleVerificationOfficer || role == authz.RoleSuperAdmin) {
			t.Fatalf("unexpected CanVerifyPractitioner for %s", role)
		}
		if authz.CanManageBilling(actor) != (role == authz.RoleFinanceAdmin || role == authz.RoleSuperAdmin) {
			t.Fatalf("unexpected CanManageBilling for %s", role)
		}
		if authz.CanManageOps(actor) != (role == authz.RoleOpsAdmin || role == authz.RoleSuperAdmin) {
			t.Fatalf("unexpected CanManageOps for %s", role)
		}
	}

	// Nil user ID & missing MFA edge cases
	clientID := uuid.New()
	pracID := uuid.New()
	interpID := uuid.New()
	if (authz.Actor{}).HasStaffMFA() {
		t.Fatal("nil user must not pass HasStaffMFA")
	}
	if authz.CanWriteNotes(authz.Actor{UserID: uuid.New(), ActiveRole: authz.RolePractitioner, MFAVerified: false}, uuid.New()) {
		t.Fatal("practitioner without MFA must not write notes")
	}
	if authz.CanReadMessages(authz.Actor{UserID: clientID, ActiveRole: authz.RoleClient}, clientID, pracID, false) != true {
		t.Fatal("client should read own room messages")
	}
	if authz.CanReadMessages(authz.Actor{UserID: pracID, ActiveRole: authz.RolePractitioner, MFAVerified: true}, clientID, pracID, false) != true {
		t.Fatal("assigned practitioner should read room messages")
	}
	if authz.CanReadMessages(authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleSuperAdmin, MFAVerified: true}, clientID, pracID, true) != true {
		t.Fatal("super_admin with break-glass should read messages")
	}
	if authz.CanReadMessages(authz.Actor{UserID: uuid.New(), ActiveRole: authz.RolePractitioner, MFAVerified: false}, clientID, pracID, false) {
		t.Fatal("practitioner without MFA must not read messages")
	}
	if !authz.CanJoinCall(authz.Actor{UserID: clientID, ActiveRole: authz.RoleClient}, clientID, pracID, interpID) {
		t.Fatal("booked client should join call")
	}
	if !authz.CanJoinCall(authz.Actor{UserID: pracID, ActiveRole: authz.RolePractitioner, MFAVerified: true}, clientID, pracID, interpID) {
		t.Fatal("booked practitioner should join call")
	}
	if authz.CanJoinCall(authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleOpsAdmin, MFAVerified: true}, clientID, pracID, interpID) {
		t.Fatal("ops_admin must not join call")
	}
	if authz.CanJoinCall(authz.Actor{UserID: pracID, ActiveRole: authz.RolePractitioner, MFAVerified: false}, clientID, pracID, interpID) {
		t.Fatal("practitioner without MFA must not join call")
	}
	if !authz.CanViewOrgUtilisation(superAdmin, orgID, 10) {
		t.Fatal("super_admin should view org utilisation when cohort >= 10")
	}
	if authz.CanVerifyPractitioner(authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleVerificationOfficer, MFAVerified: false}) {
		t.Fatal("verification officer without MFA must be refused")
	}
	if authz.CanManageOps(authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleOpsAdmin, MFAVerified: false}) {
		t.Fatal("ops admin without MFA must be refused")
	}
	if authz.CanManageBilling(authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleFinanceAdmin, MFAVerified: false}) {
		t.Fatal("finance admin without MFA must be refused")
	}
	if authz.CanBreakGlass(authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleSuperAdmin, MFAVerified: false}, "reason") {
		t.Fatal("super_admin without MFA must not break glass")
	}
	if authz.CanAcceptHighRiskClient(authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleClient}, true, 0) {
		t.Fatal("client cannot accept high-risk client")
	}
}
