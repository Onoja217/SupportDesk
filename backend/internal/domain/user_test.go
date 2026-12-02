package domain

import "testing"

func TestUserRoleIsValid(t *testing.T) {
	tests := []struct {
		role UserRole
		want bool
	}{
		{role: RoleCustomer, want: true},
		{role: RoleAgent, want: true},
		{role: RoleAdmin, want: true},
		{role: UserRole("owner"), want: false},
		{role: UserRole(""), want: false},
	}

	for _, tt := range tests {
		t.Run(string(tt.role), func(t *testing.T) {
			if got := tt.role.IsValid(); got != tt.want {
				t.Fatalf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}
