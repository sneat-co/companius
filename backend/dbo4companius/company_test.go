package dbo4companius

import "testing"

func TestCompanyBase_Validate(t *testing.T) {
	tests := []struct {
		name    string
		base    CompanyBase
		wantErr bool
	}{
		{name: "empty", wantErr: true},
		{name: "family", base: CompanyBase{Kind: "private", Type: "family"}},
		{name: "private title is rejected", base: CompanyBase{Kind: "private", Type: "family", Title: "Family"}, wantErr: true},
		{name: "valid work", base: CompanyBase{Kind: "work", Type: "work", Title: "Acme"}},
		{name: "missing kind", base: CompanyBase{Type: "work", Title: "Acme"}, wantErr: true},
		{name: "missing type", base: CompanyBase{Kind: "work", Title: "Acme"}, wantErr: true},
		{name: "work missing title", base: CompanyBase{Kind: "work", Type: "work"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.base.Validate()
			if tt.wantErr && err == nil {
				t.Fatal("expected validation error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}

func TestCompanyDbo_Validate(t *testing.T) {
	validBase := CompanyBase{Kind: "work", Type: "work", Title: "Acme"}
	tests := []struct {
		name    string
		company CompanyDbo
		wantErr bool
	}{
		{name: "valid without counts", company: CompanyDbo{CompanyBase: validBase}},
		{name: "valid counts", company: CompanyDbo{CompanyBase: validBase, NumberOf: map[string]int{"members": 3, "documents": 0}}},
		{name: "invalid base", company: CompanyDbo{}, wantErr: true},
		{name: "negative count", company: CompanyDbo{CompanyBase: validBase, NumberOf: map[string]int{"members": -1}}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.company.Validate()
			if tt.wantErr && err == nil {
				t.Fatal("expected validation error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}
