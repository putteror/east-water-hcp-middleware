package service

import (
	"context"
	"errors"
	"testing"

	"eastwater-backend/internal/adapter/hikcentral"
	"eastwater-backend/internal/core/common"
	"eastwater-backend/internal/core/schema"
)

func TestPersonService(t *testing.T) {
	mockPort := hikcentral.NewMockAdapter()
	svc := NewPersonService(mockPort)
	ctx := context.Background()

	t.Run("GetPeople - returns seeded people", func(t *testing.T) {
		query := schema.PersonSearchQuery{}
		list, page, err := svc.GetPeople(ctx, query)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(list) < 2 {
			t.Errorf("expected at least 2 people, got %d", len(list))
		}
		if page.TotalRows < 2 {
			t.Errorf("expected total rows >= 2, got %d", page.TotalRows)
		}
	})

	t.Run("GetPersonByCode - existing record", func(t *testing.T) {
		resp, err := svc.GetPersonByCode(ctx, "P001")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if resp.PersonCode != "P001" {
			t.Errorf("expected P001, got %s", resp.PersonCode)
		}
	})

	t.Run("CreatePerson - valid new person", func(t *testing.T) {
		req := &schema.CreatePersonRequest{
			PersonName:        "Anan Sukkasem",
			PersonCode:        "P099",
			LicensePlateTexts: []string{"3กก9999", "4ขข8888"},
			StartDateTime:     "2026-05-01T08:00:00Z",
			EndDateTime:       "2026-12-31T18:00:00Z",
		}

		resp, err := svc.CreatePerson(ctx, req)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if resp.PersonCode != "P099" {
			t.Errorf("expected PersonCode P099, got %s", resp.PersonCode)
		}
		if resp.Action != "created" {
			t.Errorf("expected action created, got %s", resp.Action)
		}
	})

	t.Run("CreatePerson - conflict already exists", func(t *testing.T) {
		req := &schema.CreatePersonRequest{
			PersonName: "Duplicate Somchai",
			PersonCode: "P001",
		}
		_, err := svc.CreatePerson(ctx, req)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !errors.Is(err, common.ErrAlreadyExists) {
			t.Errorf("expected ErrAlreadyExists, got %v", err)
		}
	})

	t.Run("UpdatePerson - success on existing person", func(t *testing.T) {
		req := &schema.UpdatePersonRequest{
			PersonName:        "Somchai Updated Name",
			LicensePlateTexts: []string{"9กก9999"},
		}
		resp, err := svc.UpdatePerson(ctx, "P001", req)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if resp.PersonName != "Somchai Updated Name" {
			t.Errorf("expected updated name, got %s", resp.PersonName)
		}
		if resp.Action != "updated" {
			t.Errorf("expected action updated, got %s", resp.Action)
		}
	})

	t.Run("UpdatePerson - not found on unknown person", func(t *testing.T) {
		req := &schema.UpdatePersonRequest{
			PersonName: "Unknown Person",
		}
		_, err := svc.UpdatePerson(ctx, "NON_EXISTENT", req)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("UpsertPerson - updates existing", func(t *testing.T) {
		req := &schema.CreatePersonRequest{
			PersonCode: "P002",
			PersonName: "Wichai Upserted",
		}
		resp, err := svc.UpsertPerson(ctx, req)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if resp.Action != "updated" {
			t.Errorf("expected action updated, got %s", resp.Action)
		}
		if resp.PersonName != "Wichai Upserted" {
			t.Errorf("expected Wichai Upserted, got %s", resp.PersonName)
		}
	})

	t.Run("UpsertPerson - creates new", func(t *testing.T) {
		req := &schema.CreatePersonRequest{
			PersonCode: "P999_NEW",
			PersonName: "Brand New Person",
		}
		resp, err := svc.UpsertPerson(ctx, req)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if resp.Action != "created" {
			t.Errorf("expected action created, got %s", resp.Action)
		}
	})

	t.Run("DeletePeople - existing person", func(t *testing.T) {
		delReq := &schema.DeletePeopleRequest{
			PersonCodes: []string{"P001"},
		}
		delResp, err := svc.DeletePeople(ctx, delReq)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if delResp.DeletedCount != 1 {
			t.Errorf("expected 1 deleted, got %d", delResp.DeletedCount)
		}
	})
}

func TestAccessLevelResolution(t *testing.T) {
	mockPort := hikcentral.NewMockAdapter()
	svc := NewPersonService(mockPort)
	ctx := context.Background()

	t.Run("GetAccessLevels returns mock access levels", func(t *testing.T) {
		items, page, err := svc.GetAccessLevels(ctx, schema.AccessLevelSearchQuery{})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(items) < 2 || page.TotalRows < 2 {
			t.Errorf("expected at least 2 access levels, got %d", len(items))
		}
	})

	t.Run("UpsertPerson resolves accessLevelNames to accessLevelIds", func(t *testing.T) {
		resp, err := svc.UpsertPerson(ctx, &schema.CreatePersonRequest{
			PersonCode:       "P_AL_001",
			PersonName:       "Access Level Tester",
			AccessLevelNames: []string{"test-ACCESS-LEVEL"},
		})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(resp.AccessLevelIDs) != 1 || resp.AccessLevelIDs[0] != "1" {
			t.Errorf("expected accessLevelIds [\"1\"], got %v", resp.AccessLevelIDs)
		}
	})

	t.Run("UpsertPerson returns error when accessLevelName is unknown or partial", func(t *testing.T) {
		_, err := svc.UpsertPerson(ctx, &schema.CreatePersonRequest{
			PersonCode:       "P_AL_002",
			PersonName:       "Unknown AL",
			AccessLevelNames: []string{"NON_EXISTENT_LEVEL"},
		})
		if err == nil {
			t.Fatal("expected error for unknown access level name, got nil")
		}
		if !errors.Is(err, common.ErrBadRequest) {
			t.Errorf("expected ErrBadRequest, got %v", err)
		}

		// Partial match must also be rejected as not found
		_, errPartial := svc.UpsertPerson(ctx, &schema.CreatePersonRequest{
			PersonCode:       "P_AL_003",
			PersonName:       "Partial AL",
			AccessLevelNames: []string{"test"},
		})
		if errPartial == nil {
			t.Fatal("expected error for partial access level name, got nil")
		}
		if !errors.Is(errPartial, common.ErrBadRequest) {
			t.Errorf("expected ErrBadRequest for partial name, got %v", errPartial)
		}
	})
}
