package hikcentral

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"eastwater-backend/internal/config"
	"eastwater-backend/internal/core/common"
	"eastwater-backend/internal/core/port"
	"eastwater-backend/internal/core/schema"
)

var _ port.HikCentralPort = (*Adapter)(nil)

// Adapter implements HikCentralPort using HikCentral Pro Visitor V2 Artemis OpenAPI
type Adapter struct {
	mu          sync.RWMutex
	cfg         config.ThirdPartyConfig
	lastModTime time.Time
	httpClient  *http.Client
}

// GetConfig returns the current ThirdPartyConfig, automatically reloading from config.json if modified on disk.
func (a *Adapter) GetConfig() config.ThirdPartyConfig {
	a.reloadIfFileChanged()
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.cfg
}

// UpdateConfig updates the adapter's ThirdPartyConfig and HTTP client timeout at runtime without restarting.
func (a *Adapter) UpdateConfig(newCfg config.ThirdPartyConfig) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if newCfg.ConfigFile == "" {
		newCfg.ConfigFile = a.cfg.ConfigFile
	}
	a.cfg = newCfg
	if newCfg.Timeout > 0 {
		a.httpClient.Timeout = newCfg.Timeout
	}
	if newCfg.ConfigFile != "" {
		if info, err := os.Stat(newCfg.ConfigFile); err == nil {
			a.lastModTime = info.ModTime()
		}
	}
}

func (a *Adapter) reloadIfFileChanged() {
	a.mu.RLock()
	configPath := a.cfg.ConfigFile
	lastMod := a.lastModTime
	a.mu.RUnlock()

	if configPath == "" {
		return
	}
	info, err := os.Stat(configPath)
	if err != nil {
		return
	}
	if !info.ModTime().After(lastMod) {
		return
	}
	loaded, err := config.LoadThirdPartyFromJSON(configPath)
	if err != nil || loaded == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	loaded.ConfigFile = configPath
	a.cfg = *loaded
	if loaded.Timeout > 0 {
		a.httpClient.Timeout = loaded.Timeout
	}
	a.lastModTime = info.ModTime()
	log.Printf("[HikCentral] Reloaded config.json (BaseURL=%s)", loaded.BaseURL)
}

func (a *Adapter) getBaseURL() string {
	return strings.TrimRight(a.GetConfig().BaseURL, "/")
}

func (a *Adapter) logDebug(format string, v ...interface{}) {
	if a.GetConfig().Debug {
		log.Printf("[HikCentral DEBUG] "+format, v...)
	}
}

func formatBadRespError(statusCode int, err error, body []byte) error {
	snippet := strings.TrimSpace(string(body))
	if len(snippet) > 150 {
		snippet = snippet[:150] + "..."
	}
	return fmt.Errorf("%w: (HTTP %d) %v | Body: %s", common.ErrThirdPartyBadResp, statusCode, err, snippet)
}

// NewAdapter creates a new HikCentral Pro HTTP adapter
func NewAdapter(cfg config.ThirdPartyConfig) *Adapter {
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // Allow self-signed SSL certs commonly used in on-premise HikCentral Pro
		},
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	var modTime time.Time
	if cfg.ConfigFile != "" {
		if info, err := os.Stat(cfg.ConfigFile); err == nil {
			modTime = info.ModTime()
		}
	}

	return &Adapter{
		cfg:         cfg,
		lastModTime: modTime,
		httpClient: &http.Client{
			Transport: transport,
			Timeout:   timeout,
		},
	}
}

// CreatePerson calls POST /artemis/api/visitor/v1/registerment directly (Unreserved Check-In)
func (a *Adapter) CreatePerson(ctx context.Context, payload *schema.HikCreatePersonPayload) (*schema.HikPersonItem, error) {
	// First check if already exists to enforce strict Create
	if _, err := a.GetPersonByCode(ctx, payload.PersonCode); err == nil {
		return nil, fmt.Errorf("%w: personCode %s already exists in HikCentral", common.ErrAlreadyExists, payload.PersonCode)
	}

	endpoint := fmt.Sprintf("%s/artemis/api/visitor/v1/registerment", a.getBaseURL())
	apptReq := a.buildAppointmentV2Payload("", payload)

	visitorInfoList := make([]schema.HikVisitorInfoWrapper, len(apptReq.VisitorInfoList))
	for i, w := range apptReq.VisitorInfoList {
		info := w.VisitorInfo
		if info.VisitorGroupName == "" {
			info.VisitorGroupName = "Visitors"
		}
		info.AccessInfo = nil
		visitorInfoList[i] = schema.HikVisitorInfoWrapper{VisitorInfo: info}
	}

	regReq := &schema.HikVisitorRegistermentRequest{
		ReceptionistID:   apptReq.ReceptionistID,
		VisitStartTime:   apptReq.AppointStartTime,
		VisitEndTime:     apptReq.AppointEndTime,
		VisitPurposeType: 0,
		VisitPurpose:     "visitor",
		VisitorInfoList:  visitorInfoList,
	}

	bodyBytes, err := json.Marshal(regReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal visitor registerment payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, err
	}

	a.logDebug("CreatePerson (Unreserved Check-In) %s -> Body: %s", endpoint, string(bodyBytes))
	a.setHeaders(req, "/artemis/api/visitor/v1/registerment", bodyBytes)

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", common.ErrThirdPartyService, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	a.logDebug("CreatePerson (Unreserved Check-In) %s -> HTTP %d: %s", endpoint, resp.StatusCode, string(respBody))

	var hikResp schema.HikApiResponse[schema.HikAppointmentV2Result]
	if err := json.Unmarshal(respBody, &hikResp); err != nil {
		return nil, formatBadRespError(resp.StatusCode, err, respBody)
	}

	if hikResp.Code != "0" {
		return nil, &common.ThirdPartyError{
			StatusCode: resp.StatusCode,
			ErrorCode:  hikResp.Code,
			Message:    hikResp.Msg,
			RawBody:    string(respBody),
		}
	}

	// Step 2: Bind Visitor ID to Access Level Privilege Group (type: 2 = visitor)
	if len(payload.AccessLevelIDs) > 0 && hikResp.Data.VisitorID != "" {
		if err := a.assignVisitorAccessLevels(ctx, hikResp.Data.VisitorID, payload.AccessLevelIDs); err != nil {
			return nil, err
		}
	}

	faceBase64 := payload.GetFaceBase64()
	return &schema.HikPersonItem{
		AppointRecordID: hikResp.Data.AppointRecordID,
		PersonID:        hikResp.Data.VisitorID,
		PersonCode:      payload.PersonCode,
		PersonName:      payload.PersonName,
		BeginTime:       apptReq.AppointStartTime,
		EndTime:         apptReq.AppointEndTime,
		Vehicles:        payload.Vehicles,
		AccessLevelIDs:  payload.AccessLevelIDs,
		HasFaceImage:    faceBase64 != "",
		FaceBase64:      faceBase64,
		FacesCount:      1,
		Status:          "CHECKED_IN",
	}, nil
}

// UpdatePerson calls POST /artemis/api/visitor/v1/registerment/update to edit a checked-in visitor record (including visitStartTime/visitEndTime)
func (a *Adapter) UpdatePerson(ctx context.Context, payload *schema.HikCreatePersonPayload) (*schema.HikPersonItem, error) {
	// 1. Resolve recordId & visitorId if not supplied
	recordID := payload.AppointRecordID
	visitorID := payload.PersonID
	existingName := ""
	existingBegin := ""
	existingEnd := ""

	if recordID == "" || visitorID == "" || payload.PersonName == "" || payload.BeginTime == "" || payload.EndTime == "" {
		existing, err := a.GetPersonByCode(ctx, payload.PersonCode)
		if err != nil {
			if recordID == "" {
				return nil, fmt.Errorf("%w: cannot update non-existent personCode %s", common.ErrNotFound, payload.PersonCode)
			}
		} else if existing != nil {
			if recordID == "" {
				recordID = existing.AppointRecordID
			}
			if visitorID == "" {
				visitorID = existing.PersonID
			}
			existingName = existing.PersonName
			existingBegin = existing.BeginTime
			existingEnd = existing.EndTime
		}
	}

	effectivePayload := *payload
	if strings.TrimSpace(effectivePayload.PersonName) == "" && existingName != "" {
		effectivePayload.PersonName = existingName
	}
	if strings.TrimSpace(effectivePayload.BeginTime) == "" && existingBegin != "" {
		effectivePayload.BeginTime = existingBegin
	}
	if strings.TrimSpace(effectivePayload.EndTime) == "" && existingEnd != "" {
		effectivePayload.EndTime = existingEnd
	}

	const hcpPath = "/artemis/api/visitor/v1/registerment/update"
	endpoint := fmt.Sprintf("%s%s", a.getBaseURL(), hcpPath)
	apptReq := a.buildAppointmentV2Payload(recordID, &effectivePayload)

	visitorInfoList := make([]schema.HikVisitorInfoWrapper, len(apptReq.VisitorInfoList))
	for i, w := range apptReq.VisitorInfoList {
		info := w.VisitorInfo
		info.VisitorID = visitorID
		if info.VisitorGroupName == "" {
			info.VisitorGroupName = "Visitors"
		}
		info.AccessInfo = nil
		visitorInfoList[i] = schema.HikVisitorInfoWrapper{VisitorInfo: info}
	}

	updateReq := &schema.HikVisitorRegistermentUpdateRequest{
		AppointRecordID:  recordID,
		ReceptionistID:   apptReq.ReceptionistID,
		VisitorID:        visitorID,
		VisitStartTime:   apptReq.AppointStartTime,
		VisitEndTime:     apptReq.AppointEndTime,
		VisitPurposeType: 0,
		VisitPurpose:     "visitor",
		VisitorInfoList:  visitorInfoList,
	}

	bodyBytes, err := json.Marshal(updateReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal registerment update payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, err
	}

	a.logDebug("UpdatePerson (registerment/update) %s -> Body: %s", endpoint, string(bodyBytes))
	a.setHeaders(req, hcpPath, bodyBytes)

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", common.ErrThirdPartyService, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	a.logDebug("UpdatePerson (registerment/update) %s -> HTTP %d: %s", endpoint, resp.StatusCode, string(respBody))

	var hikResp schema.HikApiResponse[any]
	if err := json.Unmarshal(respBody, &hikResp); err != nil {
		return nil, formatBadRespError(resp.StatusCode, err, respBody)
	}

	if hikResp.Code != "0" {
		return nil, &common.ThirdPartyError{
			StatusCode: resp.StatusCode,
			ErrorCode:  hikResp.Code,
			Message:    hikResp.Msg,
			RawBody:    string(respBody),
		}
	}

	// Re-bind Access Levels if provided
	if len(payload.AccessLevelIDs) > 0 && visitorID != "" {
		if err := a.assignVisitorAccessLevels(ctx, visitorID, payload.AccessLevelIDs); err != nil {
			return nil, err
		}
	}

	faceBase64 := payload.GetFaceBase64()
	return &schema.HikPersonItem{
		AppointRecordID: recordID,
		PersonID:        visitorID,
		PersonCode:      payload.PersonCode,
		PersonName:      effectivePayload.PersonName,
		BeginTime:       updateReq.VisitStartTime,
		EndTime:         updateReq.VisitEndTime,
		Vehicles:        payload.Vehicles,
		AccessLevelIDs:  payload.AccessLevelIDs,
		HasFaceImage:    faceBase64 != "",
		FaceBase64:      faceBase64,
		FacesCount:      1,
		Status:          "CHECKED_IN",
	}, nil
}

// UpsertPerson creates or updates a visitor reservation record
func (a *Adapter) UpsertPerson(ctx context.Context, payload *schema.HikCreatePersonPayload) (*schema.HikPersonItem, bool, error) {
	existing, err := a.GetPersonByCode(ctx, payload.PersonCode)
	if err == nil && existing != nil {
		payload.AppointRecordID = existing.AppointRecordID
		payload.PersonID = existing.PersonID
		updated, updateErr := a.UpdatePerson(ctx, payload)
		return updated, false, updateErr
	}

	created, createErr := a.CreatePerson(ctx, payload)
	return created, true, createErr
}

// GetPeople queries checked-in visitor records using POST /artemis/api/visitor/v1/register/getVistorRegisterRecord
func (a *Adapter) GetPeople(ctx context.Context, query schema.PersonSearchQuery) ([]schema.HikPersonItem, int, error) {
	const registerRecordPath = "/artemis/api/visitor/v1/register/getVistorRegisterRecord"
	endpoint := fmt.Sprintf("%s%s", a.getBaseURL(), registerRecordPath)

	loc := time.FixedZone("Asia/Bangkok", 7*3600)
	startTime := time.Now().In(loc).Add(-30 * 24 * time.Hour).Format("2006-01-02T15:04:05+07:00")
	endTime := time.Now().In(loc).Add(365 * 24 * time.Hour).Format("2006-01-02T15:04:05+07:00")

	reqBodyObj := schema.HikVisitorRegisterRecordRequest{
		PageNo:         query.Page,
		PageSize:       query.Limit,
		VisitStartTime: startTime,
		VisitEndTime:   endTime,
		VisitorName:    query.PersonName,
		CertificateNo:  query.PersonCode,
		VisitorStatus:  "0",            // "0" = Checked in
		SortField:      "visitingTime", // Required by HikCentral V3.1.1
		OrderType:      "1",            // "1" = descending (newest first)
	}

	bodyBytes, err := json.Marshal(reqBodyObj)
	if err != nil {
		return nil, 0, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, 0, err
	}

	a.logDebug("GetPeople %s -> Body: %s", endpoint, string(bodyBytes))
	a.setHeaders(req, registerRecordPath, bodyBytes)

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %v", common.ErrThirdPartyService, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}
	a.logDebug("GetPeople %s -> HTTP %d: %s", endpoint, resp.StatusCode, string(respBody))

	var hikResp schema.HikApiResponse[schema.HikVisitorRegisterRecordResult]
	if err := json.Unmarshal(respBody, &hikResp); err != nil {
		return nil, 0, formatBadRespError(resp.StatusCode, err, respBody)
	}

	if hikResp.Code != "0" {
		return nil, 0, &common.ThirdPartyError{
			StatusCode: resp.StatusCode,
			ErrorCode:  hikResp.Code,
			Message:    hikResp.Msg,
			RawBody:    string(respBody),
		}
	}

	var results []schema.HikPersonItem
	for _, item := range hikResp.Data.List {
		var visitorID, certNo, fullName, beginTime, endTime string
		var hasFace bool

		if item.VisitorBaseInfo != nil {
			visitorID = item.VisitorBaseInfo.VisitorID
			certNo = item.VisitorBaseInfo.CertificateNo
			fullName = strings.TrimSpace(item.VisitorBaseInfo.FullName)
			beginTime = item.VisitorBaseInfo.VisitStartTime
			endTime = item.VisitorBaseInfo.VisitEndTime
			hasFace = item.VisitorBaseInfo.SmallPhotoURL != ""
		}

		results = append(results, schema.HikPersonItem{
			AppointRecordID: item.RecordID,
			PersonID:        visitorID,
			PersonCode:      certNo,
			PersonName:      fullName,
			BeginTime:       beginTime,
			EndTime:         endTime,
			HasFaceImage:    hasFace,
			Status:          "CHECKED_IN",
		})
	}

	return results, hikResp.Data.TotalNum, nil
}

// GetPersonByCode retrieves single reservation record matching personCode
func (a *Adapter) GetPersonByCode(ctx context.Context, personCode string) (*schema.HikPersonItem, error) {
	list, total, err := a.GetPeople(ctx, schema.PersonSearchQuery{
		PaginationQuery: schema.PaginationQuery{Page: 1, Limit: 10},
		PersonCode:      personCode,
	})
	if err != nil {
		return nil, err
	}
	if total == 0 || len(list) == 0 {
		return nil, common.ErrNotFound
	}

	for _, item := range list {
		if item.PersonCode == personCode {
			return &item, nil
		}
	}

	return nil, common.ErrNotFound
}

// DeletePeople checks out checked-in visitors using POST /artemis/api/visitor/v1/visitor/out
// which automatically revokes all assigned access levels in HikCentral Pro.
func (a *Adapter) DeletePeople(ctx context.Context, personCodes []string) ([]string, []string, error) {
	var deleted []string
	var failed []string

	const hcpPath = "/artemis/api/visitor/v1/visitor/out"
	endpoint := fmt.Sprintf("%s%s", a.getBaseURL(), hcpPath)

	for _, code := range personCodes {
		trimmed := strings.TrimSpace(code)
		if trimmed == "" {
			continue
		}

		// Look up checked-in recordId (stored in AppointRecordID)
		person, err := a.GetPersonByCode(ctx, trimmed)
		if err != nil || person.AppointRecordID == "" {
			failed = append(failed, trimmed)
			continue
		}

		reqBodyBytes, _ := json.Marshal(map[string]string{
			"appointRecordId": person.AppointRecordID,
		})

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBuffer(reqBodyBytes))
		if err != nil {
			failed = append(failed, trimmed)
			continue
		}

		a.logDebug("CheckOut (visitor/out) %s -> Body: %s", endpoint, string(reqBodyBytes))
		a.setHeaders(req, hcpPath, reqBodyBytes)

		resp, err := a.httpClient.Do(req)
		if err != nil {
			failed = append(failed, trimmed)
			continue
		}

		respBody, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		a.logDebug("CheckOut (visitor/out) %s -> HTTP %d: %s", endpoint, resp.StatusCode, string(respBody))
		if readErr != nil || resp.StatusCode >= 300 {
			failed = append(failed, trimmed)
			continue
		}

		var hikResp schema.HikApiResponse[any]
		if err := json.Unmarshal(respBody, &hikResp); err != nil || hikResp.Code != "0" {
			failed = append(failed, trimmed)
			continue
		}

		deleted = append(deleted, trimmed)
	}

	if len(deleted) == 0 && len(failed) > 0 {
		return nil, failed, fmt.Errorf("%w: failed to check out requested personCodes", common.ErrNotFound)
	}

	return deleted, failed, nil
}

// CheckHealth verifies connection to HikCentral Pro
func (a *Adapter) CheckHealth(ctx context.Context) error {
	endpoint := fmt.Sprintf("%s/artemis/api/common/v1/version", a.getBaseURL())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	a.setHeaders(req, "/artemis/api/common/v1/version", nil)

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return fmt.Errorf("hikcentral server returned status %d", resp.StatusCode)
	}

	return nil
}

// assignVisitorAccessLevels calls POST /artemis/api/acs/v1/privilege/group/single/addPersons
// to bind Access Level IDs to a checked-in visitor (type: 2 = visitor).
func (a *Adapter) assignVisitorAccessLevels(ctx context.Context, visitorID string, accessLevelIDs []string) error {
	endpoint := fmt.Sprintf("%s/artemis/api/acs/v1/privilege/group/single/addPersons", a.getBaseURL())

	for _, rawID := range accessLevelIDs {
		groupID := strings.TrimSpace(rawID)
		if groupID == "" {
			continue
		}

		reqPayload := &schema.HikPrivilegeGroupAddPersonsRequest{
			PrivilegeGroupID: groupID,
			Type:             2, // 2 = visitor
			List: []schema.HikPrivilegeGroupPersonItem{
				{ID: visitorID},
			},
		}

		bodyBytes, err := json.Marshal(reqPayload)
		if err != nil {
			return fmt.Errorf("failed to marshal privilege group addPersons payload: %w", err)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBuffer(bodyBytes))
		if err != nil {
			return err
		}

		a.logDebug("CreatePerson (Step 2: addPersons) %s -> Body: %s", endpoint, string(bodyBytes))
		a.setHeaders(req, "/artemis/api/acs/v1/privilege/group/single/addPersons", bodyBytes)

		resp, err := a.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("%w: %v", common.ErrThirdPartyService, err)
		}

		respBody, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return err
		}
		a.logDebug("CreatePerson (Step 2: addPersons) %s -> HTTP %d: %s", endpoint, resp.StatusCode, string(respBody))

		var hikResp schema.HikApiResponse[any]
		if err := json.Unmarshal(respBody, &hikResp); err != nil {
			return formatBadRespError(resp.StatusCode, err, respBody)
		}

		if hikResp.Code != "0" {
			return &common.ThirdPartyError{
				StatusCode: resp.StatusCode,
				ErrorCode:  hikResp.Code,
				Message:    hikResp.Msg,
				RawBody:    string(respBody),
			}
		}
	}

	return nil
}

// GetAccessLevels calls POST /artemis/api/acs/v1/privilege/group to list Access Levels (privilege groups).
func (a *Adapter) GetAccessLevels(ctx context.Context, query schema.AccessLevelSearchQuery) ([]schema.AccessLevelInfo, int, error) {
	query.SetDefaults()

	endpoint := fmt.Sprintf("%s/artemis/api/acs/v1/privilege/group", a.getBaseURL())
	reqBody := schema.HikPrivilegeGroupListRequest{
		PageNo:   query.Page,
		PageSize: query.Limit,
		Type:     query.Type,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to marshal privilege group request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, 0, err
	}

	a.logDebug("GetAccessLevels %s -> Body: %s", endpoint, string(bodyBytes))
	a.setHeaders(req, "/artemis/api/acs/v1/privilege/group", bodyBytes)

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %v", common.ErrThirdPartyService, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}
	a.logDebug("GetAccessLevels %s -> HTTP %d: %s", endpoint, resp.StatusCode, string(respBody))

	var hikResp schema.HikApiResponse[schema.HikPrivilegeGroupListResult]
	if err := json.Unmarshal(respBody, &hikResp); err != nil {
		return nil, 0, formatBadRespError(resp.StatusCode, err, respBody)
	}

	if hikResp.Code != "0" {
		return nil, 0, &common.ThirdPartyError{
			StatusCode: resp.StatusCode,
			ErrorCode:  hikResp.Code,
			Message:    hikResp.Msg,
			RawBody:    string(respBody),
		}
	}

	searchLower := strings.ToLower(strings.TrimSpace(query.Search))
	items := make([]schema.AccessLevelInfo, 0, len(hikResp.Data.List))
	for _, raw := range hikResp.Data.List {
		if searchLower != "" {
			if !strings.Contains(strings.ToLower(raw.PrivilegeGroupName), searchLower) &&
				!strings.Contains(strings.ToLower(raw.PrivilegeGroupID), searchLower) &&
				!strings.Contains(strings.ToLower(raw.Description), searchLower) {
				continue
			}
		}

		info := schema.AccessLevelInfo{
			PrivilegeGroupID:   raw.PrivilegeGroupID,
			PrivilegeGroupName: raw.PrivilegeGroupName,
			Description:        raw.Description,
			IsDefault:          raw.IsDefault,
		}
		if raw.TimeSchedule != nil {
			info.ScheduleCode = raw.TimeSchedule.IndexCode
			info.ScheduleName = raw.TimeSchedule.Name
		}
		for _, elWrap := range raw.ElementList {
			if elWrap.Element == nil {
				continue
			}
			elInfo := schema.AccessLevelElementInfo{
				ID: elWrap.Element.ID,
			}
			if elWrap.Element.BaseInfo != nil {
				elInfo.ElementType = elWrap.Element.BaseInfo.ElementType
				elInfo.Name = elWrap.Element.BaseInfo.Name
				elInfo.AreaName = elWrap.Element.BaseInfo.AreaName
				elInfo.AreaID = elWrap.Element.BaseInfo.AreaID
			}
			info.Elements = append(info.Elements, elInfo)
		}
		items = append(items, info)
	}

	total := hikResp.Data.Total
	if searchLower != "" {
		total = len(items)
	}

	return items, total, nil
}

func normalizeHikDateTime(input string, defaultOffset time.Duration) string {
	loc := time.FixedZone("Asia/Bangkok", 7*3600)
	now := time.Now().In(loc)

	if strings.TrimSpace(input) == "" {
		return now.Add(defaultOffset).Format("2006-01-02T15:04:05+07:00")
	}

	formats := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05+07:00",
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04",
		"2006-01-02",
	}

	var parsed time.Time
	var err error
	for _, f := range formats {
		parsed, err = time.Parse(f, strings.TrimSpace(input))
		if err == nil {
			break
		}
	}

	if err != nil {
		return now.Add(defaultOffset).Format("2006-01-02T15:04:05+07:00")
	}

	parsedInLoc := parsed.In(loc)
	// For appointment start time, HikCentral rejects times in the past
	if defaultOffset <= 0 && parsedInLoc.Before(now.Add(-1*time.Minute)) {
		parsedInLoc = now
	}

	return parsedInLoc.Format("2006-01-02T15:04:05+07:00")
}

// buildAppointmentV2Payload constructs the HikVisitorAppointmentV2Request payload
func (a *Adapter) buildAppointmentV2Payload(appointRecordID string, payload *schema.HikCreatePersonPayload) *schema.HikVisitorAppointmentV2Request {
	startTime := normalizeHikDateTime(payload.BeginTime, 0)
	var endTime string
	if strings.TrimSpace(payload.EndTime) == "" {
		loc := time.FixedZone("Asia/Bangkok", 7*3600)
		now := time.Now().In(loc)
		endOfToday := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, loc)
		endTime = endOfToday.Format("2006-01-02T15:04:05+07:00")
	} else {
		endTime = normalizeHikDateTime(payload.EndTime, 24*time.Hour)
	}

	givenName, familyName := splitName(payload.PersonName)

	plateNo := ""
	if len(payload.Vehicles) > 0 {
		plateNo = payload.Vehicles[0].PlateNo
	}

	var faces []schema.HikFaceDataItem
	if faceStr := payload.GetFaceBase64(); faceStr != "" {
		faces = append(faces, schema.HikFaceDataItem{FaceData: faceStr})
	}

	var accessInfo *schema.HikAppointmentAccessInfo
	if len(payload.AccessLevelIDs) > 0 {
		var list []schema.HikAppointmentAccessLevelWrapper
		for _, idStr := range payload.AccessLevelIDs {
			if idInt, err := strconv.Atoi(strings.TrimSpace(idStr)); err == nil {
				list = append(list, schema.HikAppointmentAccessLevelWrapper{
					AccessLevel: schema.HikAppointmentAccessLevel{
						ID: idInt,
					},
				})
			}
		}
		if len(list) > 0 {
			accessInfo = &schema.HikAppointmentAccessInfo{
				AccessLevelList: list,
			}
		}
	}

	return &schema.HikVisitorAppointmentV2Request{
		AppointRecordID:  appointRecordID,
		AppointStartTime: startTime,
		AppointEndTime:   endTime,
		VisitReasonType:  0, // 0-business
		AccessInfo:       accessInfo,
		VisitorInfoList: []schema.HikVisitorInfoWrapper{
			{
				VisitorInfo: schema.HikVisitorInfo{
					VisitorGivenName:  givenName,
					VisitorFamilyName: familyName,
					Gender:            0, // 0-unknown
					PlateNo:           plateNo,
					CertificateType:   111,
					CertificateNo:     payload.PersonCode,
					Faces:             faces,
				},
			},
		},
	}
}

func (a *Adapter) setHeaders(req *http.Request, path string, body []byte) {
	accept := "application/json"
	contentType := "application/json"

	req.Header.Set("Accept", accept)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("userId", "admin")

	cfg := a.GetConfig()
	if cfg.APIKey != "" {
		req.Header.Set("x-ca-key", cfg.APIKey)
		if cfg.Secret != "" {
			signature := a.generateArtemisSignature(req.Method, path, accept, contentType, cfg.Secret)
			req.Header.Set("x-ca-signature", signature)
		}
	}
}

func (a *Adapter) generateArtemisSignature(method, path, accept, contentType, secret string) string {
	stringToSign := fmt.Sprintf("%s\n%s\n%s\n%s", strings.ToUpper(method), accept, contentType, path)
	a.logDebug("StringToSign:\n%s", stringToSign)

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(stringToSign))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func splitName(fullName string) (string, string) {
	parts := strings.Fields(strings.TrimSpace(fullName))
	if len(parts) == 0 {
		return "Unknown", "."
	}
	if len(parts) == 1 {
		return parts[0], "."
	}
	return parts[0], strings.Join(parts[1:], " ")
}
