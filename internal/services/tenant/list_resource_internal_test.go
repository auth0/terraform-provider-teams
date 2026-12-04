package tenant

import (
	"testing"
	"time"

	teams "github.com/auth0/teams-go"
)

type fakeTenant struct {
	id, name, domain, environment, locality string
	tag                                     teams.EnvironmentTypeEnum
}

func (f fakeTenant) GetTenantID() string                          { return f.id }
func (f fakeTenant) GetTenantName() string                        { return f.name }
func (f fakeTenant) GetDomain() string                            { return f.domain }
func (f fakeTenant) GetEnvironment() string                       { return f.environment }
func (f fakeTenant) GetLocality() string                          { return f.locality }
func (f fakeTenant) GetEnvironmentTag() teams.EnvironmentTypeEnum { return f.tag }
func (f fakeTenant) GetCreatedAt() teams.CreatedAt                { return time.Unix(0, 0) }

func TestListResultModel(t *testing.T) {
	tests := map[string]struct {
		in              fakeTenant
		wantEnvironment string
		wantLocality    string
	}{
		"public keeps locality only": {
			in:           fakeTenant{id: "1", environment: "TUS-1", locality: "tus", tag: "development"},
			wantLocality: "tus",
		},
		"private keeps environment only": {
			in:              fakeTenant{id: "2", environment: "stage-space-aws-0227", locality: "tus"},
			wantEnvironment: "stage-space-aws-0227",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := listResultModel(tc.in)
			if got.Environment.ValueString() != tc.wantEnvironment || got.Environment.IsNull() != (tc.wantEnvironment == "") {
				t.Errorf("environment = %v, want %q", got.Environment, tc.wantEnvironment)
			}
			if got.Locality.ValueString() != tc.wantLocality || got.Locality.IsNull() != (tc.wantLocality == "") {
				t.Errorf("locality = %v, want %q", got.Locality, tc.wantLocality)
			}
		})
	}
}
