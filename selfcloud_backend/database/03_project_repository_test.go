package database

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"testing"
)

func TestProjectRepository(t *testing.T) {
	db := testDB(t)
	repo := ProjectRepository{db: db}
	ctx := t.Context()
	org := createOrganization(t, db, "organization")

	projects, err := repo.ListProjects(ctx)
	if err != nil || len(projects) != 0 {
		t.Fatalf("list empty projects: got %v, error %v", projects, err)
	}
	description := "project description"
	project := ProjectEntity{Name: "project", OrganizationID: org.ID, Description: &description}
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
	if err := repo.CreateProject(ctx, &ProjectEntity{Name: "orphan", OrganizationID: uuid.New()}); err == nil {
		t.Error("creating a project with an unknown organization should fail")
	}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := repo.ListProjects(cancelled); !errors.Is(err, context.Canceled) {
		t.Errorf("list with cancelled context: got %v, want context.Canceled", err)
	}
	if err := repo.CreateProject(cancelled, &ProjectEntity{Name: "cancelled", OrganizationID: org.ID}); !errors.Is(err, context.Canceled) {
		t.Errorf("create with cancelled context: got %v, want context.Canceled", err)
	}
}
