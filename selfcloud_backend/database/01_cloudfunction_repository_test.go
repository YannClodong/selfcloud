package database

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestCloudFunctionRepository(t *testing.T) {
	db := testDB(t)
	repo := CloudFunctionRepository{db: db}
	org := createOrganization(t, db, "first")
	project := createProject(t, db, org.ID, "first project")
	otherProject := createProject(t, db, org.ID, "second project")
	functions := []CloudFunctionEntity{
		{Name: "first", ProjectID: project.ID},
		{Name: "second", ProjectID: project.ID},
		{Name: "other", ProjectID: otherProject.ID},
	}
	if err := db.Create(&functions).Error; err != nil {
		t.Fatalf("create cloud function fixtures: %v", err)
	}

	t.Run("list scoped and paginated", func(t *testing.T) {
		all, err := repo.GetAll(t.Context(), project.ID.String(), 1, 10)
		if err != nil {
			t.Fatalf("list cloud functions: %v", err)
		}
		if len(all) != 2 {
			t.Fatalf("expected 2 cloud functions, got %v", all)
		}
		seen := make(map[uuid.UUID]bool)
		for page := 1; page <= 2; page++ {
			got, err := repo.GetAll(t.Context(), project.ID.String(), page, 1)
			if err != nil || len(got) != 1 {
				t.Fatalf("page %d: got %v, error %v", page, got, err)
			}
			seen[got[0].ID] = true
		}
		if !seen[functions[0].ID] || !seen[functions[1].ID] || seen[functions[2].ID] {
			t.Fatalf("unexpected paginated results: %v", seen)
		}
		empty, err := repo.GetAll(t.Context(), project.ID.String(), 3, 1)
		if err != nil || len(empty) != 0 {
			t.Fatalf("page past end: got %v, error %v", empty, err)
		}
	})

	t.Run("get by ID", func(t *testing.T) {
		got, err := repo.GetByID(t.Context(), project.ID.String(), functions[0].ID.String())
		if err != nil || got == nil || got.ID != functions[0].ID || got.ProjectID != project.ID {
			t.Fatalf("get cloud function: got %+v, error %v", got, err)
		}
	})
	t.Run("get inaccessible or missing", func(t *testing.T) {
		for _, id := range []uuid.UUID{functions[2].ID, uuid.New()} {
			got, err := repo.GetByID(t.Context(), project.ID.String(), id.String())
			if got != nil || !errors.Is(err, gorm.ErrRecordNotFound) {
				t.Errorf("get inaccessible cloud function %s: got %+v, error %v", id, got, err)
			}
		}
	})
}
