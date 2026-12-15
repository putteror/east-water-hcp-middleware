package schema

import (
	"encoding/json"
	"fmt"
	"mime/multipart"
	"strings"
	"time"
)

// FlexStringSlice supports unmarshaling from []string, []int, raw string, or single number
type FlexStringSlice []string

func (f *FlexStringSlice) UnmarshalJSON(data []byte) error {
	var rawList []interface{}
	if err := json.Unmarshal(data, &rawList); err == nil {
		for _, item := range rawList {
			switch v := item.(type) {
			case string:
				if trimmed := strings.TrimSpace(v); trimmed != "" {
					*f = append(*f, trimmed)
				}
			case float64:
				*f = append(*f, fmt.Sprintf("%.0f", v))
			}
		}
		return nil
	}

	var singleStr string
	if err := json.Unmarshal(data, &singleStr); err == nil {
		for _, p := range strings.Split(singleStr, ",") {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				*f = append(*f, trimmed)
			}
		}
		return nil
	}

	var singleNum float64
	if err := json.Unmarshal(data, &singleNum); err == nil {
		*f = append(*f, fmt.Sprintf("%.0f", singleNum))
		return nil
	}

	return nil
}

func (f FlexStringSlice) ToStringSlice() []string {
	if len(f) == 0 {
		return nil
	}
	return []string(f)
}

// CreatePersonRequest maps JSON payload (or multipart/form-data) received from VMS software
type CreatePersonRequest struct {
	PersonName          string                  `json:"personName" form:"personName" binding:"required" example:"Somchai Jaidee"`
	PersonCode          string                  `json:"personCode" form:"personCode" binding:"required" example:"P001"`
	LicensePlateTexts   []string              `json:"licensePlateTexts,omitempty" form:"licensePlateTexts" example:"1กก1234,2ขข5678"`
	LicensePlateTextRaw string                `json:"licensePlateText,omitempty" form:"licensePlateText" swaggerignore:"true"` // Fallback for single or comma-separated value
	// AccessLevelIDs: HikCentral Access Level IDs (Specify either accessLevelIds OR accessLevelNames). Accepts array of strings or numbers (e.g. ["1", "2"] or [1, 2])
	AccessLevelIDs      FlexStringSlice       `json:"accessLevelIds,omitempty" form:"accessLevelIds" example:"1,2"`
	AccessLevelIDRaw    string                `json:"accessLevelId,omitempty" form:"accessLevelId" swaggerignore:"true"`
	// AccessLevelNames: HikCentral Access Level Names (auto-mapped to IDs via /privilege/group, e.g. ["test-ACCESS-LEVEL"])
	AccessLevelNames    FlexStringSlice       `json:"accessLevelNames,omitempty" form:"accessLevelNames" example:"test-ACCESS-LEVEL"`
	AccessLevelNameRaw  string                `json:"accessLevelName,omitempty" form:"accessLevelName" swaggerignore:"true"`
	StartDateTime       string                `json:"startDateTime,omitempty" form:"startDateTime" example:"2026-01-01T00:00:00Z"`
	EndDateTime         string                `json:"endDateTime,omitempty" form:"endDateTime" example:"2026-12-31T23:59:59Z"`
	FaceImage           string                `json:"faceImage,omitempty" form:"faceImageBase64" example:"/9j/4AAQSkZJRgABAQEASABIAAD/2wBDAP...mockBase64..."` // Base64 JPEG/PNG string
	FaceImageFile       *multipart.FileHeader `json:"-" form:"faceImage" swaggerignore:"true"`                                                                   // Multipart upload fallback
}

// GetFaceImageFile retrieves the primary uploaded face image file
func (r *CreatePersonRequest) GetFaceImageFile() *multipart.FileHeader {
	return r.FaceImageFile
}

// GetAccessLevelIDs extracts access level IDs whether passed as array or comma-separated string
func (r *CreatePersonRequest) GetAccessLevelIDs() []string {
	if len(r.AccessLevelIDs) > 0 {
		return r.AccessLevelIDs.ToStringSlice()
	}
	return splitCommaValues(r.AccessLevelIDRaw)
}

// GetAccessLevelNames extracts access level names whether passed as array or comma-separated string
func (r *CreatePersonRequest) GetAccessLevelNames() []string {
	if len(r.AccessLevelNames) > 0 {
		return r.AccessLevelNames.ToStringSlice()
	}
	return splitCommaValues(r.AccessLevelNameRaw)
}

func splitCommaValues(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	var res []string
	for _, p := range parts {
		if val := strings.TrimSpace(p); val != "" {
			res = append(res, val)
		}
	}
	return res
}

// GetLicensePlateList extracts license plates whether sent as array or comma-separated string
func (r *CreatePersonRequest) GetLicensePlateList() []string {
	var results []string
	for _, lp := range r.LicensePlateTexts {
		trimmed := strings.TrimSpace(lp)
		if trimmed != "" {
			// In case it's comma-separated inside one element
			parts := strings.Split(trimmed, ",")
			for _, p := range parts {
				if val := strings.TrimSpace(p); val != "" {
					results = append(results, val)
				}
			}
		}
	}
	if len(results) == 0 && r.LicensePlateTextRaw != "" {
		parts := strings.Split(r.LicensePlateTextRaw, ",")
		for _, p := range parts {
			if val := strings.TrimSpace(p); val != "" {
				results = append(results, val)
			}
		}
	}
	return results
}

// DeletePeopleRequest represents the payload for deleting people by personCode list
type DeletePeopleRequest struct {
	PersonCodes []string `json:"personCodes" binding:"required,min=1" example:"P001,P002"`
}

// PersonSearchQuery maps query parameters for listing people
type PersonSearchQuery struct {
	PaginationQuery
	PersonName string `form:"personName"`
	PersonCode string `form:"personCode"`
	Code       string `form:"code"` // Alias for personCode
}

// SetDefaults applies pagination defaults and aliases code to personCode
func (q *PersonSearchQuery) SetDefaults() {
	q.PaginationQuery.SetDefaults()
	if q.PersonCode == "" && q.Code != "" {
		q.PersonCode = q.Code
	}
}

// PersonBasicInfo represents lightweight person record returned in list response
type PersonBasicInfo struct {
	PersonCode        string   `json:"personCode" example:"P001"`
	PersonName        string   `json:"personName" example:"Somchai Jaidee"`
	LicensePlateTexts []string `json:"licensePlateTexts,omitempty" example:"1กก1234"`
	AccessLevelIDs    []string `json:"accessLevelIds,omitempty" example:"1,2"`
	StartDateTime     string   `json:"startDateTime,omitempty" example:"2026-01-01T00:00:00Z"`
	EndDateTime       string   `json:"endDateTime,omitempty" example:"2026-12-31T23:59:59Z"`
	HasFaceImage      bool     `json:"hasFaceImage" example:"true"`
	Status            string   `json:"status" example:"ACTIVE"`
}

// PersonResponse represents full response when creating, updating, or retrieving a person
type PersonResponse struct {
	Action            string    `json:"action,omitempty" example:"created"` // "created" or "updated"
	PersonCode        string    `json:"personCode" example:"P001"`
	PersonName        string    `json:"personName" example:"Somchai Jaidee"`
	LicensePlateTexts []string  `json:"licensePlateTexts,omitempty" example:"1กก1234"`
	AccessLevelIDs    []string  `json:"accessLevelIds,omitempty" example:"1,2"`
	StartDateTime     string    `json:"startDateTime,omitempty" example:"2026-01-01T00:00:00Z"`
	EndDateTime       string    `json:"endDateTime,omitempty" example:"2026-12-31T23:59:59Z"`
	HasFaceImage      bool      `json:"hasFaceImage" example:"true"`
	FaceImage         string    `json:"faceImage,omitempty" example:"/9j/4AAQSkZJRgABAQEASABIAAD/2wBDAP...mockBase64..."` // Single Base64 JPEG string
	Status            string    `json:"status" example:"ACTIVE"`
	ProcessedAt       time.Time `json:"processedAt"`
}

// UpdatePersonRequest maps JSON payload (or multipart/form-data) for updating an existing person
type UpdatePersonRequest struct {
	PersonName          string                `json:"personName,omitempty" form:"personName" example:"Somchai Updated"`
	LicensePlateTexts   []string              `json:"licensePlateTexts,omitempty" form:"licensePlateTexts" example:"9กก9999"`
	LicensePlateTextRaw string                `json:"licensePlateText,omitempty" form:"licensePlateText" swaggerignore:"true"`
	// AccessLevelIDs: HikCentral Access Level IDs (Specify either accessLevelIds OR accessLevelNames). Accepts array of strings or numbers (e.g. ["1", "2"] or [1, 2])
	AccessLevelIDs      FlexStringSlice       `json:"accessLevelIds,omitempty" form:"accessLevelIds" example:"1,2"`
	AccessLevelIDRaw    string                `json:"accessLevelId,omitempty" form:"accessLevelId" swaggerignore:"true"`
	// AccessLevelNames: HikCentral Access Level Names (auto-mapped to IDs via /privilege/group, e.g. ["test-ACCESS-LEVEL"])
	AccessLevelNames    FlexStringSlice       `json:"accessLevelNames,omitempty" form:"accessLevelNames" example:"test-ACCESS-LEVEL"`
	AccessLevelNameRaw  string                `json:"accessLevelName,omitempty" form:"accessLevelName" swaggerignore:"true"`
	StartDateTime       string                `json:"startDateTime,omitempty" form:"startDateTime" example:"2026-01-01T00:00:00Z"`
	EndDateTime         string                `json:"endDateTime,omitempty" form:"endDateTime" example:"2026-12-31T23:59:59Z"`
	FaceImage           string                `json:"faceImage,omitempty" form:"faceImageBase64" example:"/9j/4AAQSkZJRgABAQEASABIAAD/2wBDAP...mockBase64..."` // Updated Base64 JPEG/PNG string
	FaceImageFile       *multipart.FileHeader `json:"-" form:"faceImage" swaggerignore:"true"`                                                           // Multipart upload fallback
}

// GetFaceImageFile retrieves the primary uploaded face image file
func (r *UpdatePersonRequest) GetFaceImageFile() *multipart.FileHeader {
	return r.FaceImageFile
}

// GetAccessLevelIDs extracts access level IDs whether passed as array or comma-separated string
func (r *UpdatePersonRequest) GetAccessLevelIDs() []string {
	if len(r.AccessLevelIDs) > 0 {
		return r.AccessLevelIDs.ToStringSlice()
	}
	return splitCommaValues(r.AccessLevelIDRaw)
}

// GetAccessLevelNames extracts access level names whether passed as array or comma-separated string
func (r *UpdatePersonRequest) GetAccessLevelNames() []string {
	if len(r.AccessLevelNames) > 0 {
		return r.AccessLevelNames.ToStringSlice()
	}
	return splitCommaValues(r.AccessLevelNameRaw)
}

func (r *UpdatePersonRequest) GetLicensePlateList() []string {
	var results []string
	for _, lp := range r.LicensePlateTexts {
		trimmed := strings.TrimSpace(lp)
		if trimmed != "" {
			parts := strings.Split(trimmed, ",")
			for _, p := range parts {
				if val := strings.TrimSpace(p); val != "" {
					results = append(results, val)
				}
			}
		}
	}
	if len(results) == 0 && r.LicensePlateTextRaw != "" {
		parts := strings.Split(r.LicensePlateTextRaw, ",")
		for _, p := range parts {
			if val := strings.TrimSpace(p); val != "" {
				results = append(results, val)
			}
		}
	}
	return results
}

// PersonDeleteResponse represents result of batch delete operation
type PersonDeleteResponse struct {
	TotalRequested int      `json:"totalRequested"`
	DeletedCount   int      `json:"deletedCount"`
	DeletedCodes   []string `json:"deletedCodes"`
	FailedCodes    []string `json:"failedCodes,omitempty"`
}
