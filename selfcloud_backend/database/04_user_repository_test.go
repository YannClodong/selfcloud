package database

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestUserRepository(t *testing.T) {

	db := testDB(t)
	repo := UserRepository{db: db}
	org := createOrganization(t, db, "organization")
	name := "test user"
	user := UserEntity{ID: uuid.NewString(), Email: "user@example.test", Name: name, OrganizationID: &org.ID}
	t.Run("create", func(t *testing.T) {
		if err := repo.EnsureUser(t.Context(), &user); err != nil {
			t.Fatalf("create user: %v", err)
		}
		var count int64
		if err := db.Table("users").Where("id = ?", user.ID).Count(&count).Error; err != nil || count != 1 {
			t.Fatalf("check persisted user: count %d, error %v", count, err)
		}
	})
	t.Run("get existing", func(t *testing.T) {
		existingID := uuid.NewString()
		if err := db.Exec("INSERT INTO users (id, name, email, organization_id) VALUES (?, ?, ?, ?)", existingID, name, user.Email, org.ID).Error; err != nil {
			t.Fatalf("create user fixture: %v", err)
		}
		got, err := repo.GetByID(t.Context(), existingID)
		if err != nil || got == nil {
			t.Fatalf("get user: got %+v, error %v", got, err)
		}
		if got.ID != existingID || got.Email != user.Email || got.Name != name || got.OrganizationID == nil || *got.OrganizationID != org.ID {
			t.Errorf("unexpected user: %+v", got)
		}
	})
	t.Run("get missing", func(t *testing.T) {
		got, err := repo.GetByID(t.Context(), uuid.NewString())
		if got != nil || !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Errorf("get missing user: got %+v, error %v", got, err)
		}
	})
}
