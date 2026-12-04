package database_organizations_test

import (
	"context"
	"errors"
	"testing"

	"github.com/YannClodong/selfcloud/selfcloud_backend/database/internal/testutils"
	database_organizations "github.com/YannClodong/selfcloud/selfcloud_backend/database/organizations"
	"github.com/google/uuid"
)

func TestOrganizationRepository(t *testing.T) {
	db := testutils.TestDB(t)
	repo := database_organizations.NewOrganizationRepository(db)
	ctx := t.Context()

	organizations, err := repo.ListOrganizations(ctx)
	if err != nil || len(organizations) != 0 {
		t.Fatalf("list empty organizations: got %v, error %v", organizations, err)
	}
	description := "organization description"
	org := database_organizations.OrganizationEntity{Name: "organization", Description: &description}
	if err := repo.CreateOrganization(ctx, &org); err != nil {
		t.Fatalf("create organization: %v", err)
	}
	if org.ID == uuid.Nil {
		t.Fatal("create organization did not populate ID")
	}
	organizations, err = repo.ListOrganizations(ctx)
	if err != nil || len(organizations) != 1 {
		t.Fatalf("list organizations: got %v, error %v", organizations, err)
	}
	if got := organizations[0]; got.ID != org.ID || got.Name != org.Name || got.Description == nil || *got.Description != description {
		t.Fatalf("unexpected organization: %+v", got)
	}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := repo.ListOrganizations(cancelled); !errors.Is(err, context.Canceled) {
		t.Errorf("list with cancelled context: got %v, want context.Canceled", err)
	}
	if err := repo.CreateOrganization(cancelled, &database_organizations.OrganizationEntity{Name: "cancelled"}); !errors.Is(err, context.Canceled) {
		t.Errorf("create with cancelled context: got %v, want context.Canceled", err)
	}
}
