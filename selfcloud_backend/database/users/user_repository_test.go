package database_users_test

import (
	"errors"
	"testing"

	"github.com/YannClodong/selfcloud/selfcloud_backend/database/internal/testutils"
	database_users "github.com/YannClodong/selfcloud/selfcloud_backend/database/users"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestUserRepository(t *testing.T) {

	db := testutils.TestDB(t)
	repo := database_users.NewUserRepository(db)
	org := testutils.CreateOrganization(t, db, "organization")
	name := "test user"
	user := database_users.UserEntity{ID: uuid.NewString(), Email: "user@example.test", Name: name, OrganizationID: &org.ID}
	t.Run("create", func(t *testing.T) {
		if err := repo.EnsureUser(t.Context(), &user); err != nil {
			t.Fatalf("create user: %v", err)
		}
		var count int64
		if err := db.Table("users").Where("id = ?", user.ID).Count(&count).Error; err != nil || count != 1 {
			t.Fatalf("check persisted user: count %d, error %v", count, err)
		}
	})
	t.Run("ensure existing user updates profile and keeps organization", func(t *testing.T) {
		id := uuid.NewString()
		first := database_users.UserEntity{ID: id, Email: "ensure@example.test", Name: "Before", OrganizationID: &org.ID}
		if err := repo.EnsureUser(t.Context(), &first); err != nil {
			t.Fatalf("create user: %v", err)
		}
		login := database_users.UserEntity{ID: id, Email: "ensure-new@example.test", Name: "After"}
		if err := repo.EnsureUser(t.Context(), &login); err != nil {
			t.Fatalf("ensure existing user: %v", err)
		}
		var count int64
		if err := db.Table("users").Where("id = ?", id).Count(&count).Error; err != nil || count != 1 {
			t.Fatalf("user duplicated: count %d, error %v", count, err)
		}
		got, err := repo.GetByID(t.Context(), id)
		if err != nil {
			t.Fatalf("get user: %v", err)
		}
		if got.Name != "After" || got.Email != "ensure-new@example.test" || got.OrganizationID == nil || *got.OrganizationID != org.ID {
			t.Errorf("unexpected user after re-login: %+v", got)
		}
	})
	t.Run("get existing", func(t *testing.T) {
		existingID := uuid.NewString()
		email := "existing@example.test"
		if err := db.Exec("INSERT INTO users (id, name, email, organization_id) VALUES (?, ?, ?, ?)", existingID, name, email, org.ID).Error; err != nil {
			t.Fatalf("create user fixture: %v", err)
		}
		got, err := repo.GetByID(t.Context(), existingID)
		if err != nil || got == nil {
			t.Fatalf("get user: got %+v, error %v", got, err)
		}
		if got.ID != existingID || got.Email != email || got.Name != name || got.OrganizationID == nil || *got.OrganizationID != org.ID {
			t.Errorf("unexpected user: %+v", got)
		}
	})
	t.Run("get missing", func(t *testing.T) {
		got, err := repo.GetByID(t.Context(), uuid.NewString())
		if got != nil || !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Errorf("get missing user: got %+v, error %v", got, err)
		}
	})

	t.Run("list with filters", func(t *testing.T) {
		org := testutils.CreateOrganization(t, db, "filter organization")
		marker := uuid.NewString()
		users := []database_users.UserEntity{
			{ID: uuid.NewString(), Email: marker + "-alice@example.test", Name: marker + " Alice", OrganizationID: &org.ID},
			{ID: uuid.NewString(), Email: marker + "-alicia@example.test", Name: marker + " Alicia"},
			{ID: uuid.NewString(), Email: marker + "-bob@example.test", Name: marker + " Bob", OrganizationID: &org.ID},
		}
		if err := db.Create(&users).Error; err != nil {
			t.Fatalf("create user fixtures: %v", err)
		}

		tests := []struct {
			name    string
			filters []database_users.UserFilter
			wantIDs []string
		}{
			{name: "search group", filters: []database_users.UserFilter{database_users.SearchUser(marker)}, wantIDs: []string{users[0].ID, users[1].ID, users[2].ID}},
			{name: "search by name", filters: []database_users.UserFilter{database_users.SearchUser(marker + " Ali")}, wantIDs: []string{users[0].ID, users[1].ID}},
			{name: "with organization", filters: []database_users.UserFilter{database_users.SearchUser(marker), database_users.UserWithOrganization()}, wantIDs: []string{users[0].ID, users[2].ID}},
			{name: "without organization", filters: []database_users.UserFilter{database_users.SearchUser(marker), database_users.UserWithoutOrganization()}, wantIDs: []string{users[1].ID}},
			{name: "combined filters", filters: []database_users.UserFilter{database_users.SearchUser(marker + " Ali"), database_users.UserWithOrganization()}, wantIDs: []string{users[0].ID}},
			{name: "no matches", filters: []database_users.UserFilter{database_users.SearchUser(marker + " missing")}, wantIDs: []string{}},
		}
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				got, err := repo.ListUsers(t.Context(), test.filters...)
				if err != nil {
					t.Fatalf("list users: %v", err)
				}
				gotIDs := make(map[string]bool, len(got))
				for _, user := range got {
					gotIDs[user.ID] = true
				}
				if len(gotIDs) != len(test.wantIDs) {
					t.Fatalf("got user IDs %v, want %v", gotIDs, test.wantIDs)
				}
				for _, id := range test.wantIDs {
					if !gotIDs[id] {
						t.Errorf("user ID %q not found in results %v", id, gotIDs)
					}
				}
			})
		}
	})

	t.Run("set and get organization", func(t *testing.T) {
		firstOrg := testutils.CreateOrganization(t, db, "first user organization")
		secondOrg := testutils.CreateOrganization(t, db, "second user organization")
		user := database_users.UserEntity{ID: uuid.NewString(), Email: "organization-user@example.test", Name: "Organization user", OrganizationID: &firstOrg.ID}
		if err := db.Create(&user).Error; err != nil {
			t.Fatalf("create user fixture: %v", err)
		}

		gotOrg, err := repo.GetUserOrganization(t.Context(), user.ID)
		if err != nil || gotOrg == nil || gotOrg.ID != firstOrg.ID {
			t.Fatalf("get initial user organization: got %+v, error %v", gotOrg, err)
		}

		secondOrgID := secondOrg.ID.String()
		gotOrg, err = repo.SetUserOrganization(t.Context(), user.ID, &secondOrgID)
		if err != nil || gotOrg == nil || gotOrg.ID != secondOrg.ID {
			t.Fatalf("set user organization: got %+v, error %v", gotOrg, err)
		}
		gotOrg, err = repo.GetUserOrganization(t.Context(), user.ID)
		if err != nil || gotOrg == nil || gotOrg.ID != secondOrg.ID {
			t.Fatalf("get updated user organization: got %+v, error %v", gotOrg, err)
		}
	})

	t.Run("get organization for user without organization", func(t *testing.T) {
		user := database_users.UserEntity{ID: uuid.NewString(), Email: "unassigned@example.test", Name: "Unassigned"}
		if err := db.Create(&user).Error; err != nil {
			t.Fatalf("create user fixture: %v", err)
		}
		got, err := repo.GetUserOrganization(t.Context(), user.ID)
		if got != nil || !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Errorf("get organization for unassigned user: got %+v, error %v", got, err)
		}
	})

	t.Run("set organization for missing user", func(t *testing.T) {
		org := testutils.CreateOrganization(t, db, "missing user organization")
		orgID := org.ID.String()
		got, err := repo.SetUserOrganization(t.Context(), uuid.NewString(), &orgID)
		if got != nil || !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Errorf("set organization for missing user: got %+v, error %v", got, err)
		}
	})
}
