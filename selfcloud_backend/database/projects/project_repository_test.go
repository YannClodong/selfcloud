package database_projects_test

import (
	"context"
	"errors"
	"testing"

	"github.com/YannClodong/selfcloud/selfcloud_backend/database/internal/testutils"
	database_projects "github.com/YannClodong/selfcloud/selfcloud_backend/database/projects"
	"github.com/google/uuid"
)

func TestProjectRepository(t *testing.T) {
	db := testutils.TestDB(t)
	repo := database_projects.NewProjectRepository(db)
	ctx := t.Context()
	org := testutils.CreateOrganization(t, db, "organization")

	projects, err := repo.ListProjects(ctx)
	if err != nil || len(projects) != 0 {
		t.Fatalf("list empty projects: got %v, error %v", projects, err)
	}
	description := "project description"
	project := database_projects.ProjectEntity{Name: "project", OrganizationID: org.ID, Description: &description}
	if err := repo.CreateProject(ctx, &project); err != nil {
		t.Fatalf("create project: %v", err)
	}
	if project.ID == uuid.Nil {
		t.Fatal("create project did not populate ID")
	}
	projects, err = repo.ListProjects(ctx)
	if err != nil || len(projects) != 1 {
		t.Fatalf("list projects: got %v, error %v", projects, err)
	}
	if got := projects[0]; got.ID != project.ID || got.Name != project.Name || got.OrganizationID != org.ID || got.Description == nil || *got.Description != description {
		t.Fatalf("unexpected project: %+v", got)
	}
	withOrganization, err := repo.GetProjectById(ctx, project.ID, database_projects.GetProjectByIdOptions{IncludeOrganization: true})
	if err != nil || withOrganization == nil || withOrganization.Organization.ID != org.ID {
		t.Fatalf("get project with organization: got %+v, error %v", withOrganization, err)
	}
	if err := repo.CreateProject(ctx, &database_projects.ProjectEntity{Name: "orphan", OrganizationID: uuid.New()}); err == nil {
		t.Error("creating a project with an unknown organization should fail")
	}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := repo.ListProjects(cancelled); !errors.Is(err, context.Canceled) {
		t.Errorf("list with cancelled context: got %v, want context.Canceled", err)
	}
	if err := repo.CreateProject(cancelled, &database_projects.ProjectEntity{Name: "cancelled", OrganizationID: org.ID}); !errors.Is(err, context.Canceled) {
		t.Errorf("create with cancelled context: got %v, want context.Canceled", err)
	}
}
