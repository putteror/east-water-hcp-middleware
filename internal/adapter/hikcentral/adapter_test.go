package hikcentral

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"eastwater-backend/internal/config"
	"eastwater-backend/internal/core/schema"
)

func TestHikCentralAdapter_VisitorV2(t *testing.T) {
	registermentCalled := false
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch r.URL.Path {
		case "/artemis/api/visitor/v2/appointment":
			_ = json.NewEncoder(w).Encode(schema.HikApiResponse[schema.HikAppointmentV2Result]{
				Code: "0",
				Msg:  "Success",
				Data: schema.HikAppointmentV2Result{
					AppointRecordID: "rec-test-999",
					VisitorID:       "vis-test-999",
					AppointCode:     "CODE999",
				},
			})

		case "/artemis/api/visitor/v1/registerment":
			registermentCalled = true
			var regReq schema.HikVisitorRegistermentRequest
			_ = json.NewDecoder(r.Body).Decode(&regReq)
			if regReq.AppointID != "" {
				t.Errorf("expected empty appointId for unreserved check-in, got %s", regReq.AppointID)
			}
			_ = json.NewEncoder(w).Encode(schema.HikApiResponse[schema.HikAppointmentV2Result]{
				Code: "0",
				Msg:  "Success",
				Data: schema.HikAppointmentV2Result{
					AppointRecordID: "rec-test-999",
					VisitorID:       "vis-test-999",
				},
			})

		case "/artemis/api/acs/v1/privilege/group/single/addPersons":
			var addReq schema.HikPrivilegeGroupAddPersonsRequest
			_ = json.NewDecoder(r.Body).Decode(&addReq)
			if addReq.Type != 2 || addReq.PrivilegeGroupID != "1" {
				t.Errorf("unexpected addPersons payload: %+v", addReq)
			}
			_ = json.NewEncoder(w).Encode(schema.HikApiResponse[string]{
				Code: "0",
				Msg:  "Success",
				Data: "",
			})

		case "/artemis/api/visitor/v1/registerment/update":
			var updReq schema.HikVisitorRegistermentUpdateRequest
			_ = json.NewDecoder(r.Body).Decode(&updReq)
			if updReq.AppointRecordID == "" || updReq.VisitStartTime == "" || updReq.VisitEndTime == "" {
				t.Errorf("unexpected registerment/update payload: %+v", updReq)
			}
			_ = json.NewEncoder(w).Encode(schema.HikApiResponse[string]{
				Code: "0",
				Msg:  "Success",
				Data: "",
			})

		case "/artemis/api/visitor/v1/register/getVistorRegisterRecord":
			var reqBody schema.HikVisitorRegisterRecordRequest
			_ = json.NewDecoder(r.Body).Decode(&reqBody)

			if reqBody.CertificateNo == "NEW_P999" {
				_ = json.NewEncoder(w).Encode(schema.HikApiResponse[schema.HikVisitorRegisterRecordResult]{
					Code: "0",
					Msg:  "Success",
					Data: schema.HikVisitorRegisterRecordResult{
						TotalNum:  0,
						PageIndex: 1,
						PageSize:  10,
						List:      []schema.HikVisitorRegisterRecordItem{},
					},
				})
				return
			}

			_ = json.NewEncoder(w).Encode(schema.HikApiResponse[schema.HikVisitorRegisterRecordResult]{
				Code: "0",
				Msg:  "Success",
				Data: schema.HikVisitorRegisterRecordResult{
					TotalNum:  1,
					PageIndex: 1,
					PageSize:  10,
					List: []schema.HikVisitorRegisterRecordItem{
						{
							RecordID:      "rec-test-999",
							RegisterTime:  "2026-05-01T08:00:00+07:00",
							VisitorStatus: "0",
							VisitorBaseInfo: &schema.HikVisitorRegisterBaseInfo{
								VisitorID:      "vis-test-999",
								VisitStartTime: "2026-05-01T08:00:00+07:00",
								VisitEndTime:   "2026-12-31T18:00:00+07:00",
								FullName:       "Somchai Jaidee",
								CertificateNo:  "P001",
							},
						},
					},
				},
			})

		case "/artemis/api/visitor/v1/visitor/out":
			_ = json.NewEncoder(w).Encode(schema.HikApiResponse[string]{
				Code: "0",
				Msg:  "Success",
				Data: "",
			})

		case "/artemis/api/acs/v1/privilege/group":
			_ = json.NewEncoder(w).Encode(schema.HikApiResponse[schema.HikPrivilegeGroupListResult]{
				Code: "0",
				Msg:  "Success",
				Data: schema.HikPrivilegeGroupListResult{
					Total:    1,
					PageNo:   1,
					PageSize: 10,
					List: []schema.HikPrivilegeGroupItem{
						{
							PrivilegeGroupID:   "1",
							PrivilegeGroupName: "test-ACCESS-LEVEL",
							IsDefault:          1,
							TimeSchedule:       &schema.HikPrivilegeTimeSchedule{IndexCode: "1", Name: "All-day"},
							ElementList: []schema.HikPrivilegeElementWrapper{
								{
									Element: &schema.HikPrivilegeElement{
										ID: 1,
										BaseInfo: &schema.HikPrivilegeElementBaseInfo{
											ElementType: 1002,
											Name:        "door1",
											AreaName:    "Area1",
											AreaID:      1,
										},
									},
								},
							},
						},
					},
				},
			})

		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	adapter := NewAdapter(config.ThirdPartyConfig{
		BaseURL: ts.URL,
		APIKey:  "test-app-key",
		Secret:  "test-app-secret",
		Timeout: 5 * time.Second,
	})

	ctx := context.Background()

	t.Run("GetPeople - lists appointments", func(t *testing.T) {
		list, total, err := adapter.GetPeople(ctx, schema.PersonSearchQuery{
			PaginationQuery: schema.PaginationQuery{Page: 1, Limit: 10},
		})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if total != 1 {
			t.Errorf("expected total 1, got %d", total)
		}
		if len(list) != 1 || list[0].PersonCode != "P001" {
			t.Errorf("expected personCode P001, got %+v", list)
		}
	})

	t.Run("CreatePerson - unreserved check-in and assigns access level", func(t *testing.T) {
		registermentCalled = false
		item, err := adapter.CreatePerson(ctx, &schema.HikCreatePersonPayload{
			PersonCode:     "NEW_P999",
			PersonName:     "Wichai S.",
			BeginTime:      "2026-06-01T00:00:00+07:00",
			EndTime:        "2026-12-31T23:59:59+07:00",
			Vehicles:       []schema.HikVehicleData{{PlateNo: "5กก5555"}},
			AccessLevelIDs: []string{"1"},
		})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if item.AppointRecordID != "rec-test-999" {
			t.Errorf("expected appointRecordId rec-test-999, got %s", item.AppointRecordID)
		}
		if !registermentCalled {
			t.Errorf("expected /artemis/api/visitor/v1/registerment to be called")
		}
		if item.Status != "CHECKED_IN" {
			t.Errorf("expected status CHECKED_IN, got %s", item.Status)
		}
	})

	t.Run("UpdatePerson - edits checked-in time via registerment/update", func(t *testing.T) {
		item, err := adapter.UpdatePerson(ctx, &schema.HikCreatePersonPayload{
			PersonCode: "P001",
			BeginTime:  "2026-12-15T22:30:00+07:00",
			EndTime:    "2026-12-16T23:59:59+07:00",
		})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if item.AppointRecordID != "rec-test-999" {
			t.Errorf("expected rec-test-999, got %s", item.AppointRecordID)
		}
		if item.EndTime != "2026-12-16T23:59:59+07:00" {
			t.Errorf("expected updated EndTime, got %s", item.EndTime)
		}
		if item.PersonName != "Somchai Jaidee" {
			t.Errorf("expected fallback PersonName Somchai Jaidee, got %s", item.PersonName)
		}
	})

	t.Run("DeletePeople - calls visitor/out checkout", func(t *testing.T) {
		deleted, failed, err := adapter.DeletePeople(ctx, []string{"P001"})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(deleted) != 1 || deleted[0] != "P001" {
			t.Errorf("expected P001 deleted, got %v, failed %v", deleted, failed)
		}
	})

	t.Run("GetAccessLevels - lists privilege groups", func(t *testing.T) {
		levels, total, err := adapter.GetAccessLevels(ctx, schema.AccessLevelSearchQuery{
			PaginationQuery: schema.PaginationQuery{Page: 1, Limit: 10},
			Type:            2,
		})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if total != 1 || len(levels) != 1 {
			t.Fatalf("expected 1 access level, got total=%d len=%d", total, len(levels))
		}
		if levels[0].PrivilegeGroupID != "1" || levels[0].PrivilegeGroupName != "test-ACCESS-LEVEL" {
			t.Errorf("unexpected access level: %+v", levels[0])
		}
		if len(levels[0].Elements) != 1 || levels[0].Elements[0].Name != "door1" {
			t.Errorf("expected element door1, got %+v", levels[0].Elements)
		}
	})
}
