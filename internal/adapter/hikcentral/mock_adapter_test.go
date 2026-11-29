package hikcentral

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"eastwater-backend/internal/core/schema"
)

func TestMockAdapter_FilePersistence(t *testing.T) {
	tempDir := t.TempDir()
	tempFilePath := filepath.Join(tempDir, "mock-test.json")

	t.Setenv("MOCK_DATA_PATH", tempFilePath)

	// 1. Initializing adapter should seed file
	adapter := NewMockAdapter()
	ctx := context.Background()

	people, total, err := adapter.GetPeople(ctx, schema.PersonSearchQuery{
		PaginationQuery: schema.PaginationQuery{Page: 1, Limit: 10},
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if total != 2 || len(people) != 2 {
		t.Fatalf("expected 2 seeded people, got total=%d, len=%d", total, len(people))
	}

	// Verify file was written to disk
	if _, err := os.Stat(tempFilePath); os.IsNotExist(err) {
		t.Fatalf("expected mock file to be created at %s", tempFilePath)
	}

	// 2. Create person and verify saved
	_, err = adapter.CreatePerson(ctx, &schema.HikCreatePersonPayload{
		PersonCode: "P999",
		PersonName: "Test Persist Person",
	})
	if err != nil {
		t.Fatalf("failed to create person: %v", err)
	}

	// 3. New adapter instance loading same file
	adapter2 := NewMockAdapter()
	p999, err := adapter2.GetPersonByCode(ctx, "P999")
	if err != nil {
		t.Fatalf("expected P999 to persist across instances, got error: %v", err)
	}
	if p999.PersonName != "Test Persist Person" {
		t.Errorf("expected name 'Test Persist Person', got %s", p999.PersonName)
	}

	// 4. Delete person
	deleted, failed, err := adapter2.DeletePeople(ctx, []string{"P999"})
	if err != nil || len(deleted) != 1 || len(failed) != 0 {
		t.Fatalf("failed to delete person: %v", err)
	}

	// 5. Verify deleted in new instance
	adapter3 := NewMockAdapter()
	_, err = adapter3.GetPersonByCode(ctx, "P999")
	if err == nil {
		t.Errorf("expected P999 to be deleted from file, but was found")
	}
}

