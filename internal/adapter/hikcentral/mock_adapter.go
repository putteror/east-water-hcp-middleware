package hikcentral

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"eastwater-backend/internal/core/common"
	"eastwater-backend/internal/core/port"
	"eastwater-backend/internal/core/schema"
	"github.com/google/uuid"
)

var _ port.HikCentralPort = (*MockAdapter)(nil)

// MockAdapter provides JSON file-backed store simulating HikCentral Pro OpenAPI
type MockAdapter struct {
	mu       sync.RWMutex
	filePath string
	lastMod  time.Time
	people   map[string]*schema.HikPersonItem // Keyed by PersonCode
}

// isRunningTests detects if current process is running under go test
func isRunningTests() bool {
	return flag.Lookup("test.v") != nil
}

// resolveMockFilePath searches for mock-data.json relative to the module root or env
func resolveMockFilePath() string {
	if p := os.Getenv("MOCK_DATA_PATH"); p != "" {
		return p
	}

	// In unit test runner without explicit MOCK_DATA_PATH, don't mutate mock-data.json
	if isRunningTests() {
		return ""
	}

	dir, err := os.Getwd()
	if err == nil {
		curr := dir
		for {
			target := filepath.Join(curr, "mock-data.json")
			if _, err := os.Stat(target); err == nil {
				return target
			}
			if _, err := os.Stat(filepath.Join(curr, "go.mod")); err == nil {
				return filepath.Join(curr, "mock-data.json")
			}
			parent := filepath.Dir(curr)
			if parent == curr {
				break
			}
			curr = parent
		}
	}

	return "mock-data.json"
}

// NewMockAdapter initializes a mock HikCentral Pro adapter backed by mock-data.json
func NewMockAdapter() *MockAdapter {
	filePath := resolveMockFilePath()
	m := &MockAdapter{
		filePath: filePath,
		people:   make(map[string]*schema.HikPersonItem),
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.filePath != "" {
		// If mock-data.json exists, load it; otherwise seed defaults and write to file
		if err := m.loadFromFileLocked(); err != nil || len(m.people) == 0 {
			m.seedDefaults()
			_ = m.saveToFileLocked()
		}
	} else {
		m.seedDefaults()
	}

	return m
}

func (m *MockAdapter) seedDefaults() {
	m.people["P001"] = &schema.HikPersonItem{
		AppointRecordID: "APPT-001",
		PersonID:        "550e8400-e29b-41d4-a716-446655440001",
		PersonCode:      "P001",
		PersonName:      "Somchai Jaidee",
		BeginTime:       "2026-01-01T00:00:00Z",
		EndTime:         "2026-12-31T23:59:59Z",
		Vehicles: []schema.HikVehicleData{
			{PlateNo: "1กก1234"},
		},
		AccessLevelIDs: []string{"1"},
		HasFaceImage:   true,
		FaceBase64:     "/9j/4AAQSkZJRgABAQEASABIAAD/2wBDAP...mockBase64...",
		Status:         "ACTIVE",
	}

	m.people["P002"] = &schema.HikPersonItem{
		AppointRecordID: "APPT-002",
		PersonID:        "550e8400-e29b-41d4-a716-446655440002",
		PersonCode:      "P002",
		PersonName:      "Wichai Raksa",
		BeginTime:       "2026-02-01T00:00:00Z",
		EndTime:         "2026-11-30T23:59:59Z",
		Vehicles: []schema.HikVehicleData{
			{PlateNo: "2ขข5678"},
		},
		AccessLevelIDs: []string{"1", "2"},
		HasFaceImage:   true,
		FaceBase64:     "/9j/4AAQSkZJRgABAQEASABIAAD/2wBDAP...mockBase64P2...",
		Status:         "ACTIVE",
	}
}

// loadFromFileLocked reads mock-data.json and updates in-memory map
func (m *MockAdapter) loadFromFileLocked() error {
	if m.filePath == "" {
		return nil
	}

	fi, err := os.Stat(m.filePath)
	if err != nil {
		return err
	}

	// If file was not modified since last read, no need to re-parse
	if fi.ModTime().Equal(m.lastMod) && len(m.people) > 0 {
		return nil
	}

	bytes, err := os.ReadFile(m.filePath)
	if err != nil {
		return err
	}

	var list []*schema.HikPersonItem
	if err := json.Unmarshal(bytes, &list); err != nil {
		return err
	}

	newMap := make(map[string]*schema.HikPersonItem, len(list))
	for _, item := range list {
		if item.PersonCode != "" {
			newMap[item.PersonCode] = item
		}
	}

	m.people = newMap
	m.lastMod = fi.ModTime()
	return nil
}

// saveToFileLocked serializes people map to mock-data.json with indentation
func (m *MockAdapter) saveToFileLocked() error {
	if m.filePath == "" {
		return nil
	}

	list := make([]*schema.HikPersonItem, 0, len(m.people))
	for _, p := range m.people {
		list = append(list, p)
	}

	// Sort by PersonCode for consistent JSON ordering
	sort.Slice(list, func(i, j int) bool {
		return list[i].PersonCode < list[j].PersonCode
	})

	bytes, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(m.filePath, bytes, 0644); err != nil {
		return err
	}

	if fi, err := os.Stat(m.filePath); err == nil {
		m.lastMod = fi.ModTime()
	}
	return nil
}

func (m *MockAdapter) GetPeople(ctx context.Context, query schema.PersonSearchQuery) ([]schema.HikPersonItem, int, error) {
	m.mu.Lock()
	_ = m.loadFromFileLocked()
	m.mu.Unlock()

	m.mu.RLock()
	defer m.mu.RUnlock()

	var matched []schema.HikPersonItem
	// Sort by PersonCode for stable pagination
	keys := make([]string, 0, len(m.people))
	for k := range m.people {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		p := m.people[k]
		if query.PersonCode != "" && !strings.Contains(strings.ToLower(p.PersonCode), strings.ToLower(query.PersonCode)) {
			continue
		}
		if query.PersonName != "" && !strings.Contains(strings.ToLower(p.PersonName), strings.ToLower(query.PersonName)) {
			continue
		}
		matched = append(matched, *p)
	}

	total := len(matched)

	// Apply pagination slice
	start := (query.Page - 1) * query.Limit
	if start >= total {
		return []schema.HikPersonItem{}, total, nil
	}
	end := start + query.Limit
	if end > total {
		end = total
	}

	return matched[start:end], total, nil
}

func (m *MockAdapter) GetPersonByCode(ctx context.Context, personCode string) (*schema.HikPersonItem, error) {
	m.mu.Lock()
	_ = m.loadFromFileLocked()
	m.mu.Unlock()

	m.mu.RLock()
	defer m.mu.RUnlock()

	item, exists := m.people[personCode]
	if !exists {
		return nil, common.ErrNotFound
	}
	return item, nil
}

func (m *MockAdapter) CreatePerson(ctx context.Context, payload *schema.HikCreatePersonPayload) (*schema.HikPersonItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	_ = m.loadFromFileLocked()

	if _, exists := m.people[payload.PersonCode]; exists {
		return nil, fmt.Errorf("%w: personCode %s already exists in HikCentral", common.ErrAlreadyExists, payload.PersonCode)
	}

	faceStr := payload.GetFaceBase64()
	item := &schema.HikPersonItem{
		AppointRecordID: "APPT-" + uuid.New().String()[:8],
		PersonID:        uuid.New().String(),
		PersonCode:      payload.PersonCode,
		PersonName:      payload.PersonName,
		BeginTime:       payload.BeginTime,
		EndTime:         payload.EndTime,
		Vehicles:        payload.Vehicles,
		AccessLevelIDs:  payload.AccessLevelIDs,
		HasFaceImage:    faceStr != "",
		FaceBase64:      faceStr,
		Status:          "ACTIVE",
	}

	m.people[payload.PersonCode] = item
	_ = m.saveToFileLocked()

	return item, nil
}

func (m *MockAdapter) UpdatePerson(ctx context.Context, payload *schema.HikCreatePersonPayload) (*schema.HikPersonItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	_ = m.loadFromFileLocked()

	existing, exists := m.people[payload.PersonCode]
	if !exists {
		return nil, fmt.Errorf("%w: personCode %s does not exist in HikCentral", common.ErrNotFound, payload.PersonCode)
	}

	if payload.PersonName != "" {
		existing.PersonName = payload.PersonName
	}
	if payload.BeginTime != "" {
		existing.BeginTime = payload.BeginTime
	}
	if payload.EndTime != "" {
		existing.EndTime = payload.EndTime
	}
	if len(payload.Vehicles) > 0 {
		existing.Vehicles = payload.Vehicles
	}
	if len(payload.AccessLevelIDs) > 0 {
		existing.AccessLevelIDs = payload.AccessLevelIDs
	}
	if faceStr := payload.GetFaceBase64(); faceStr != "" {
		existing.FaceBase64 = faceStr
		existing.HasFaceImage = true
	}

	_ = m.saveToFileLocked()
	return existing, nil
}

func (m *MockAdapter) UpsertPerson(ctx context.Context, payload *schema.HikCreatePersonPayload) (*schema.HikPersonItem, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	_ = m.loadFromFileLocked()

	existing, exists := m.people[payload.PersonCode]
	if exists {
		// Update existing
		if payload.PersonName != "" {
			existing.PersonName = payload.PersonName
		}
		if payload.BeginTime != "" {
			existing.BeginTime = payload.BeginTime
		}
		if payload.EndTime != "" {
			existing.EndTime = payload.EndTime
		}
		if len(payload.Vehicles) > 0 {
			existing.Vehicles = payload.Vehicles
		}
		if len(payload.AccessLevelIDs) > 0 {
			existing.AccessLevelIDs = payload.AccessLevelIDs
		}
		if len(payload.FaceBase64s) > 0 {
			existing.FaceBase64s = payload.FaceBase64s
			existing.FacesCount = len(payload.FaceBase64s)
		}
		if faceStr := payload.GetFaceBase64(); faceStr != "" {
			existing.FaceBase64 = faceStr
			existing.HasFaceImage = true
		}
		_ = m.saveToFileLocked()
		return existing, false, nil
	}

	// Create new
	faceStr := payload.GetFaceBase64()
	item := &schema.HikPersonItem{
		AppointRecordID: "APPT-" + uuid.New().String()[:8],
		PersonID:        uuid.New().String(),
		PersonCode:      payload.PersonCode,
		PersonName:      payload.PersonName,
		BeginTime:       payload.BeginTime,
		EndTime:         payload.EndTime,
		Vehicles:        payload.Vehicles,
		AccessLevelIDs:  payload.AccessLevelIDs,
		HasFaceImage:    faceStr != "",
		FaceBase64:      faceStr,
		FacesCount:      len(payload.FaceBase64s),
		FaceBase64s:     payload.FaceBase64s,
		Status:          "ACTIVE",
	}

	m.people[payload.PersonCode] = item
	_ = m.saveToFileLocked()

	return item, true, nil
}

func (m *MockAdapter) DeletePeople(ctx context.Context, personCodes []string) ([]string, []string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	_ = m.loadFromFileLocked()

	var deleted []string
	var failed []string

	for _, code := range personCodes {
		trimmed := strings.TrimSpace(code)
		if trimmed == "" {
			continue
		}
		if _, exists := m.people[trimmed]; exists {
			delete(m.people, trimmed)
			deleted = append(deleted, trimmed)
		} else {
			failed = append(failed, trimmed)
		}
	}

	if len(deleted) == 0 && len(failed) > 0 {
		return nil, failed, fmt.Errorf("%w: none of the requested personCodes were found in HikCentral", common.ErrNotFound)
	}

	_ = m.saveToFileLocked()
	return deleted, failed, nil
}

func (m *MockAdapter) GetAccessLevels(ctx context.Context, query schema.AccessLevelSearchQuery) ([]schema.AccessLevelInfo, int, error) {
	query.SetDefaults()

	sample := []schema.AccessLevelInfo{
		{
			PrivilegeGroupID:   "1",
			PrivilegeGroupName: "test-ACCESS-LEVEL",
			Description:        "Visitor Main Gate & LPR",
			IsDefault:          1,
			ScheduleCode:       "1",
			ScheduleName:       "All-day",
			Elements: []schema.AccessLevelElementInfo{
				{ID: 1, ElementType: 1002, Name: "Access Control:1", AreaName: "Floor:0", AreaID: 1},
			},
		},
		{
			PrivilegeGroupID:   "2",
			PrivilegeGroupName: "VIP Access",
			Description:        "Full Building Access",
			IsDefault:          0,
			ScheduleCode:       "1",
			ScheduleName:       "All-day",
			Elements: []schema.AccessLevelElementInfo{
				{ID: 2, ElementType: 1002, Name: "Main Lobby Door", AreaName: "Building A", AreaID: 2},
			},
		},
	}

	searchLower := strings.ToLower(strings.TrimSpace(query.Search))
	var filtered []schema.AccessLevelInfo
	for _, item := range sample {
		if searchLower != "" &&
			!strings.Contains(strings.ToLower(item.PrivilegeGroupName), searchLower) &&
			!strings.Contains(strings.ToLower(item.PrivilegeGroupID), searchLower) {
			continue
		}
		filtered = append(filtered, item)
	}

	total := len(filtered)
	start := (query.Page - 1) * query.Limit
	if start >= total {
		return []schema.AccessLevelInfo{}, total, nil
	}
	end := start + query.Limit
	if end > total {
		end = total
	}
	return filtered[start:end], total, nil
}

func (m *MockAdapter) CheckHealth(ctx context.Context) error {
	return nil
}
