package auth_test

import (
	"testing"

	"github.com/spectrumwebco/django-go/src/auth"
	"github.com/spectrumwebco/django-go/src/core/models"
	"github.com/spectrumwebco/django-go/src/core/settings"
)

func TestUserAuthentication(t *testing.T) {
	config := settings.Database{
		Engine: "sqlite",
		Name:   ":memory:",
	}

	db, err := models.InitDB(config)
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}

	err = db.AutoMigrate(&auth.User{})
	if err != nil {
		t.Fatalf("Failed to create user table: %v", err)
	}

	username := "testuser"
	email := "test@example.com"
	password := "password123"

	user, err := auth.CreateUser(db, username, email, password)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	if user.Username != username {
		t.Errorf("Expected Username to be %v, got %v", username, user.Username)
	}

	if user.Email != email {
		t.Errorf("Expected Email to be %v, got %v", email, user.Email)
	}

	if user.Password == password {
		t.Error("Password was not hashed")
	}

	authenticatedUser, err := auth.Authenticate(db, username, password)
	if err != nil {
		t.Fatalf("Failed to authenticate user: %v", err)
	}

	if authenticatedUser.ID != user.ID {
		t.Errorf("Expected ID to be %v, got %v", user.ID, authenticatedUser.ID)
	}

	if authenticatedUser.Username != username {
		t.Errorf("Expected Username to be %v, got %v", username, authenticatedUser.Username)
	}

	if authenticatedUser.Email != email {
		t.Errorf("Expected Email to be %v, got %v", email, authenticatedUser.Email)
	}

	_, err = auth.Authenticate(db, username, "wrongpassword")
	if err == nil {
		t.Error("Expected authentication to fail with incorrect password")
	}

	_, err = auth.Authenticate(db, "nonexistentuser", password)
	if err == nil {
		t.Error("Expected authentication to fail with non-existent user")
	}
}

func TestUserPermissions(t *testing.T) {
	config := settings.Database{
		Engine: "sqlite",
		Name:   ":memory:",
	}

	db, err := models.InitDB(config)
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}

	err = db.AutoMigrate(&auth.User{}, &auth.Permission{}, &auth.Group{})
	if err != nil {
		t.Fatalf("Failed to create tables: %v", err)
	}

	user, err := auth.CreateUser(db, "testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	permission := auth.Permission{
		Name:         "Can view test",
		ContentType:  "test",
		CodeName:     "view_test",
	}

	result := db.Create(&permission)
	if result.Error != nil {
		t.Fatalf("Failed to create permission: %v", result.Error)
	}

	err = auth.AddPermissionToUser(db, user, permission)
	if err != nil {
		t.Fatalf("Failed to add permission to user: %v", err)
	}

	hasPermission, err := auth.UserHasPermission(db, user, "view_test")
	if err != nil {
		t.Fatalf("Failed to check if user has permission: %v", err)
	}

	if !hasPermission {
		t.Error("Expected user to have permission")
	}

	hasPermission, err = auth.UserHasPermission(db, user, "nonexistent_permission")
	if err != nil {
		t.Fatalf("Failed to check if user has permission: %v", err)
	}

	if hasPermission {
		t.Error("Expected user not to have permission")
	}

	group := auth.Group{
		Name: "Test Group",
	}

	result = db.Create(&group)
	if result.Error != nil {
		t.Fatalf("Failed to create group: %v", result.Error)
	}

	groupPermission := auth.Permission{
		Name:         "Can edit test",
		ContentType:  "test",
		CodeName:     "edit_test",
	}

	result = db.Create(&groupPermission)
	if result.Error != nil {
		t.Fatalf("Failed to create permission: %v", result.Error)
	}

	err = auth.AddPermissionToGroup(db, group, groupPermission)
	if err != nil {
		t.Fatalf("Failed to add permission to group: %v", err)
	}

	err = auth.AddUserToGroup(db, user, group)
	if err != nil {
		t.Fatalf("Failed to add user to group: %v", err)
	}

	hasPermission, err = auth.UserHasPermission(db, user, "edit_test")
	if err != nil {
		t.Fatalf("Failed to check if user has permission: %v", err)
	}

	if !hasPermission {
		t.Error("Expected user to have permission through group")
	}
}
