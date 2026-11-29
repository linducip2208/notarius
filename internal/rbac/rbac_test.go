package rbac

import "testing"

func TestNotaryCanApproveButStaffCannot(t *testing.T) {
	if !Has(RoleNotary, PermApproveDeed) {
		t.Fatal("notary must approve deeds")
	}
	if Has(RoleStaff, PermApproveDeed) {
		t.Fatal("staff must not approve deeds")
	}
	if !Has(RoleSuperAdmin, "anything.at.all") {
		t.Fatal("super admin wildcard broken")
	}
	if Has(RoleClient, PermViewFinance) {
		t.Fatal("client must not view finance")
	}
	if Has("ghost", PermViewClient) {
		t.Fatal("unknown role must have no permissions")
	}
}

func TestWebsitePermissions(t *testing.T) {
	if !Has(RoleOfficeAdmin, PermWebBranding) || !Has(RoleOfficeAdmin, PermWebDomain) {
		t.Fatal("office_admin harus kelola branding+domain")
	}
	if !Has(RoleNotary, PermWebPagesPublish) || Has(RoleStaff, PermWebPagesPublish) {
		t.Fatal("notary boleh terbitkan; staff tidak")
	}
	if Has(RoleNotary, PermWebDomain) || Has(RoleNotary, PermWebsiteManage) {
		t.Fatal("notary tidak boleh domain/manage")
	}
	if !Has(RoleStaff, PermWebPagesCreate) || Has(RoleFinance, PermWebPagesCreate) {
		t.Fatal("staff boleh buat halaman; finance tidak")
	}
	if Has(RoleClient, PermWebsiteView) {
		t.Fatal("client tidak boleh masuk admin CMS")
	}
	if !Has(RoleAuditor, PermWebAudit) || Has(RoleAuditor, PermWebPagesPublish) {
		t.Fatal("auditor: audit ya, publish tidak")
	}
	if len(Roles()) != 9 {
		t.Fatalf("harus 9 peran, dapat %d", len(Roles()))
	}
}

func TestDocManageIsNotGrantedToReadOnlyOrFinance(t *testing.T) {
	for _, r := range []string{RoleOfficeAdmin, RoleNotary, RoleSubstitute, RoleStaff, RoleDocOperator} {
		if !Has(r, PermManageDocs) {
			t.Fatalf("%s harus boleh kelola dokumen", r)
		}
	}
	for _, r := range []string{RoleFinance, RoleAuditor, RoleClient} {
		if Has(r, PermManageDocs) {
			t.Fatalf("%s tidak boleh mengubah dokumen", r)
		}
	}
}

func TestReadOnlyRoles(t *testing.T) {
	if !ReadOnly(RoleAuditor) || !ReadOnly(RoleClient) {
		t.Fatal("auditor dan client wajib read-only")
	}
	for _, r := range []string{RoleSuperAdmin, RoleOfficeAdmin, RoleNotary, RoleSubstitute, RoleStaff, RoleFinance, RoleDocOperator} {
		if ReadOnly(r) {
			t.Fatalf("peran operasional %s tidak boleh read-only", r)
		}
	}
	if ReadOnly("ghost") {
		t.Fatal("peran tak dikenal tidak boleh diklasifikasikan read-only")
	}
}
