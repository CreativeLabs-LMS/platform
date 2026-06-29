package handlers

import (
	"testing"

	"github.com/maths-lms/backend/internal/models"
)

func TestIsAllowedRole(t *testing.T) {
	allowed := []string{
		string(models.RolePupil),
		string(models.RoleTeacher),
		string(models.RoleSENCO),
		string(models.RoleHead),
		string(models.RoleITAdmin),
	}
	for _, r := range allowed {
		if !isAllowedRole(r) {
			t.Errorf("expected %q to be allowed", r)
		}
	}
	if isAllowedRole("superadmin") {
		t.Error("superadmin should not be allowed")
	}
	if isAllowedRole("") {
		t.Error("empty role should not be allowed")
	}
}
