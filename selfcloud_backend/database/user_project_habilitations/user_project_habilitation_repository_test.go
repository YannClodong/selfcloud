package database_user_project_habilitations_test

import (
	"testing"

	"github.com/YannClodong/selfcloud/selfcloud_backend/database/internal/testutils"
	database_user_project_habilitations "github.com/YannClodong/selfcloud/selfcloud_backend/database/user_project_habilitations"
	database_users "github.com/YannClodong/selfcloud/selfcloud_backend/database/users"
	"github.com/google/uuid"
)

func TestUserProjectHabilitationRepository(t *testing.T) {
	db := testutils.TestDB(t)
	repo := database_user_project_habilitations.NewUserProjectHabilitationRepository(db)
	org := testutils.CreateOrganization(t, db, "organization")
	first := testutils.CreateProject(t, db, org.ID, "first")
	second := testutils.CreateProject(t, db, org.ID, "second")
	other := testutils.CreateProject(t, db, org.ID, "other")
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
	t.Run("association preloads", func(t *testing.T) {
		var user database_users.UserEntity
		if err := db.Preload("Projects.Project").First(&user, "id = ?", userID).Error; err != nil {
			t.Fatalf("load user projects: %v", err)
		}
		if len(user.Projects) != 2 {
			t.Fatalf("expected 2 user project associations, got %+v", user.Projects)
		}
		for _, association := range user.Projects {
			if association.Project.ID.String() != association.ProjectID {
				t.Errorf("project association not loaded: %+v", association)
			}
		}

		var association database_user_project_habilitations.UserProjectHabilitationEntity
		if err := db.Preload("User").First(&association, "user_id = ? AND project_id = ?", userID, first.ID).Error; err != nil {
			t.Fatalf("load associated user: %v", err)
		}
		if association.User.ID != userID {
			t.Errorf("unexpected associated user: %+v", association.User)
		}
	})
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
