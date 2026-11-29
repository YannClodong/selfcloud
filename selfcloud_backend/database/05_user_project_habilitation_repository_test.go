package database

import (
	"github.com/google/uuid"
	"testing"
)

func TestUserProjectHabilitationRepository(t *testing.T) {
	db := testDB(t)
	repo := UserProjectHabilitationRepository{db: db}
	org := createOrganization(t, db, "organization")
	first := createProject(t, db, org.ID, "first")
	second := createProject(t, db, org.ID, "second")
	other := createProject(t, db, org.ID, "other")
	userID, otherUserID := uuid.NewString(), uuid.NewString()
	for _, id := range []string{userID, otherUserID} {
		if err := db.Exec("INSERT INTO users (id, name, email, organization_id) VALUES (?, ?, ?, ?)", id, id, id+"@example.test", org.ID).Error; err != nil {
			t.Fatalf("create user fixture: %v", err)
		}
	}
	for _, fixture := range []struct {
		userID    string
		projectID uuid.UUID
	}{{userID, first.ID}, {userID, second.ID}, {otherUserID, other.ID}} {
		if err := db.Exec("INSERT INTO user_projects_habilitations (user_id, project_id, habilitation) VALUES (?, ?, ?)", fixture.userID, fixture.projectID, "read").Error; err != nil {
			t.Fatalf("create habilitation fixture: %v", err)
		}
	}
	t.Run("assigned projects", func(t *testing.T) {
		projects, err := repo.GetUserProjects(userID)
		if err != nil {
			t.Fatalf("get user projects: %v", err)
		}
		seen := make(map[uuid.UUID]string)
		for _, project := range projects {
			seen[project.ID] = project.Name
		}
		if len(projects) != 2 || seen[first.ID] != first.Name || seen[second.ID] != second.Name {
			t.Errorf("unexpected user projects: %+v", projects)
		}
	})
	t.Run("unknown user", func(t *testing.T) {
		empty, err := repo.GetUserProjects(uuid.NewString())
		if err != nil || len(empty) != 0 {
			t.Errorf("get projects for unknown user: got %+v, error %v", empty, err)
		}
	})
}
