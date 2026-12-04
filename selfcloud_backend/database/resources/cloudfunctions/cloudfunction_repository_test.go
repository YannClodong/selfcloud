package database_cloudfunctions_test

import (
	"errors"
	"testing"

	"github.com/YannClodong/selfcloud/selfcloud_backend/database/internal/testutils"
	database_cloudfunctions "github.com/YannClodong/selfcloud/selfcloud_backend/database/resources/cloudfunctions"
	database_resources "github.com/YannClodong/selfcloud/selfcloud_backend/database/resources/resources"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestCloudFunctionRepository(t *testing.T) {
	db := testutils.TestDB(t)
	repo := database_cloudfunctions.NewCloudFunctionRepository(db)
	org := testutils.CreateOrganization(t, db, "first")
	project := testutils.CreateProject(t, db, org.ID, "first project")
	otherProject := testutils.CreateProject(t, db, org.ID, "second project")
	resources := []database_resources.ResourceEntity{
		{Name: "first", Type: "cloudfunction", ProjectID: project.ID},
		{Name: "second", Type: "cloudfunction", ProjectID: project.ID},
		{Name: "other", Type: "cloudfunction", ProjectID: otherProject.ID},
	}
	if err := db.Create(&resources).Error; err != nil {
		t.Fatalf("create resource fixtures: %v", err)
	}
	functions := []database_cloudfunctions.CloudFunctionEntity{
		{Name: "first", ResourceID: resources[0].ID},
		{Name: "second", ResourceID: resources[1].ID},
		{Name: "other", ResourceID: resources[2].ID},
	}
	if err := db.Create(&functions).Error; err != nil {
		t.Fatalf("create cloud function fixtures: %v", err)
	}
	var withResource database_cloudfunctions.CloudFunctionEntity
	if err := db.Preload("Resource.Project").First(&withResource, "resource_id = ?", functions[0].ResourceID).Error; err != nil || withResource.Resource.Project.ID != project.ID {
		t.Fatalf("load cloud function resource and project: got %+v, error %v", withResource, err)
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
			seen[got[0].ResourceID] = true
		}
		if !seen[functions[0].ResourceID] || !seen[functions[1].ResourceID] || seen[functions[2].ResourceID] {
			t.Fatalf("unexpected paginated results: %v", seen)
		}
		empty, err := repo.GetAll(t.Context(), project.ID.String(), 3, 1)
		if err != nil || len(empty) != 0 {
			t.Fatalf("page past end: got %v, error %v", empty, err)
		}
	})

	t.Run("get by ID", func(t *testing.T) {
		got, err := repo.GetByID(t.Context(), project.ID.String(), functions[0].ResourceID.String())
		if err != nil || got == nil || got.ResourceID != functions[0].ResourceID {
			t.Fatalf("get cloud function: got %+v, error %v", got, err)
		}
	})
	t.Run("get inaccessible or missing", func(t *testing.T) {
		for _, id := range []uuid.UUID{functions[2].ResourceID, uuid.New()} {
			got, err := repo.GetByID(t.Context(), project.ID.String(), id.String())
			if got != nil || !errors.Is(err, gorm.ErrRecordNotFound) {
				t.Errorf("get inaccessible cloud function %s: got %+v, error %v", id, got, err)
			}
		}
	})
}
