package schema

// HikApiResponse is the standard envelope returned by HikCentral Pro Artemis OpenAPI
type HikApiResponse[T any] struct {
	Code string `json:"code"` // "0" indicates success in HikCentral
	Msg  string `json:"msg"`
	Data T      `json:"data"`
}

// HikCreatePersonPayload is our internal payload passed from Service to Port
type HikCreatePersonPayload struct {
	AppointRecordID string           `json:"appointRecordId,omitempty"`
	PersonID        string           `json:"personId,omitempty"`
	PersonCode      string           `json:"personCode"`
	PersonName      string           `json:"personName"`
	BeginTime       string           `json:"beginTime,omitempty"`
	EndTime         string           `json:"endTime,omitempty"`
	Vehicles        []HikVehicleData `json:"vehicles,omitempty"`
	FaceBase64      string           `json:"faceBase64,omitempty"`  // Single Base64 JPEG string
	FaceBase64s     []string         `json:"faceBase64s,omitempty"` // Fallback/compat
	AccessLevelIDs  []string         `json:"accessLevelIds,omitempty"` // HikCentral Access Level IDs
}

// GetFaceBase64 retrieves the single face Base64 string
func (p *HikCreatePersonPayload) GetFaceBase64() string {
	if p.FaceBase64 != "" {
		return p.FaceBase64
	}
	if len(p.FaceBase64s) > 0 {
		return p.FaceBase64s[0]
	}
	return ""
}

// HikVehicleData represents vehicle plate info
type HikVehicleData struct {
	PlateNo string `json:"plateNo"`
}

// HikPersonItem represents visitor/person details in our port contract
type HikPersonItem struct {
	AppointRecordID string           `json:"appointRecordId,omitempty"`
	PersonID        string           `json:"personId,omitempty"`
	PersonCode      string           `json:"personCode"`
	PersonName      string           `json:"personName"`
	BeginTime       string           `json:"beginTime,omitempty"`
	EndTime         string           `json:"endTime,omitempty"`
	Vehicles        []HikVehicleData `json:"vehicles,omitempty"`
	AccessLevelIDs  []string         `json:"accessLevelIds,omitempty"`
	HasFaceImage    bool             `json:"hasFaceImage"`
	FaceBase64      string           `json:"faceBase64,omitempty"`  // Single Base64 JPEG string
	FacesCount      int              `json:"facesCount"`
	FaceBase64s     []string         `json:"faceBase64s,omitempty"`
	Status          string           `json:"status"`
}

// GetFaceBase64 retrieves the single face Base64 string
func (i *HikPersonItem) GetFaceBase64() string {
	if i.FaceBase64 != "" {
		return i.FaceBase64
	}
	if len(i.FaceBase64s) > 0 {
		return i.FaceBase64s[0]
	}
	return ""
}

// --- Official HikCentral Pro Visitor V2 / Artemis API Schemas ---

// HikVisitorAppointmentV2Request maps to POST /artemis/api/visitor/v2/appointment
type HikVisitorAppointmentV2Request struct {
	AppointRecordID  string                    `json:"appointRecordId,omitempty"` // For update
	ReceptionistID   string                    `json:"receptionistId,omitempty"`
	AppointStartTime string                    `json:"appointStartTime"` // ISO 8601 e.g. "2021-05-09T15:00:00+08:00"
	AppointEndTime   string                    `json:"appointEndTime"`
	VisitReasonType  int                       `json:"visitReasonType"` // 0-business, 1-training, 2-visit, 3-meeting, 4-others
	AccessInfo       *HikAppointmentAccessInfo `json:"accessInfo,omitempty"`
	VisitorInfoList  []HikVisitorInfoWrapper   `json:"visitorInfoList"`
}

type HikAppointmentAccessInfo struct {
	ElectrostaticDetectionType int                                `json:"electrostaticDetectionType"`
	QRCodeValidNum             int                                `json:"qrCodeValidNum"`
	AccessLevelList            []HikAppointmentAccessLevelWrapper `json:"accessLevelList,omitempty"`
}

// HikRegistermentAccessInfo matches v1/registerment where accessLevelList is an Object {id, baseInfo}
type HikRegistermentAccessInfo struct {
	ElectrostaticDetectionType int                        `json:"electrostaticDetectionType"`
	QRCodeValidNum             int                        `json:"qrCodeValidNum"`
	AccessLevelList            *HikAppointmentAccessLevel `json:"accessLevelList,omitempty"`
}

type HikAppointmentAccessLevelWrapper struct {
	AccessLevel HikAppointmentAccessLevel `json:"accessLevel"`
}

type HikAppointmentAccessLevel struct {
	ID       int                                `json:"id"`
	BaseInfo *HikAppointmentAccessLevelBaseInfo `json:"baseInfo,omitempty"`
}

type HikAppointmentAccessLevelBaseInfo struct {
	Name string `json:"name,omitempty"`
}

type HikVisitorInfoWrapper struct {
	VisitorInfo HikVisitorInfo `json:"VisitorInfo"`
}

type HikVisitorInfo struct {
	VisitorID         string                    `json:"visitorId,omitempty"`
	VisitorGivenName  string                    `json:"visitorGivenName"`
	VisitorFamilyName string                    `json:"visitorFamilyName"`
	VisitorGroupName  string                    `json:"visitorGroupName,omitempty"`
	Gender            int                       `json:"gender"` // 0-unknown, 1-male, 2-female
	PlateNo           string                    `json:"plateNo,omitempty"`
	CertificateType   int                       `json:"certificateType,omitempty"` // 111-ID card
	CertificateNo     string                    `json:"certificateNo,omitempty"`   // We map personCode here
	Remark            string            `json:"remark,omitempty"`
	AccessInfo        any               `json:"accessInfo,omitempty"`
	Faces             []HikFaceDataItem `json:"faces,omitempty"`
}

type HikFaceDataItem struct {
	FaceData string `json:"faceData"` // Base64 encoded JPEG
}

// HikAppointmentV2Result is the data payload returned by /visitor/v2/appointment
type HikAppointmentV2Result struct {
	AppointRecordID string `json:"appointRecordId"`
	VisitorID       string `json:"visitorId"`
	AppointCode     string `json:"appointCode"`
	QRCodeImage     string `json:"qrCodeImage,omitempty"`
}

// HikAppointmentListRequest maps to POST /artemis/api/visitor/v1/appointment/appointmentlist
type HikAppointmentListRequest struct {
	PageNo           int    `json:"pageNo"`
	PageSize         int    `json:"pageSize"`
	AppointStartTime string `json:"appointStartTime"`
	AppointEndTime   string `json:"appointEndTime"`
	VisitorName      string `json:"visitorName,omitempty"`
	IdentiCode       string `json:"identiCode,omitempty"` // Matches certificateNo / personCode
	AppointState     int    `json:"appointState"`         // -1 (all)
}

// HikAppointmentListResult is returned by /appointmentlist
type HikAppointmentListResult struct {
	Total    int                      `json:"total"`
	PageNo   int                      `json:"pageNo"`
	PageSize int                      `json:"pageSize"`
	List     []HikAppointmentListItem `json:"list"`
}

type HikAppointmentListItem struct {
	AppointID        string                     `json:"appointID"`
	AppointCode      string                     `json:"appointCode"`
	AppointStartTime string                     `json:"appointStartTime"`
	AppointEndTime   string                     `json:"appointEndTime"`
	AppointStatus    any                        `json:"appointStatus"`
	VisitorInfo      HikAppointmentItemVisitor  `json:"visitorInfo"`
}

type HikAppointmentItemVisitor struct {
	VisitorID         string `json:"visitorId"`
	VisitorGivenName  string `json:"visitorGivenName"`
	VisitorFamilyName string `json:"visitorFamilyName"`
	PlateNo           string `json:"plateNo,omitempty"`
	CertificateNo     string `json:"certificateNo,omitempty"`
	HaveVisitorHeadPic int   `json:"haveVisitorHeadPic"`
}

// HikVisitorRegistermentRequest maps to POST /artemis/api/visitor/v1/registerment (check-in)
type HikVisitorRegistermentRequest struct {
	ReceptionistID   string                  `json:"receptionistId,omitempty"`
	AppointID        string                  `json:"appointId,omitempty"`
	VisitorID        string                  `json:"visitorId,omitempty"`
	VisitStartTime   string                  `json:"visitStartTime"`
	VisitEndTime     string                  `json:"visitEndTime"`
	VisitPurposeType int                     `json:"visitPurposeType"`
	VisitPurpose     string                  `json:"visitPurpose,omitempty"`
	VisitorInfoList  []HikVisitorInfoWrapper `json:"visitorInfoList"`
}

// HikVisitorRegistermentUpdateRequest maps to POST /artemis/api/visitor/v1/registerment/update
type HikVisitorRegistermentUpdateRequest struct {
	AppointRecordID  string                  `json:"appointRecordId"`
	ReceptionistID   string                  `json:"receptionistId,omitempty"`
	VisitorID        string                  `json:"visitorId,omitempty"`
	VisitStartTime   string                  `json:"visitStartTime"`
	VisitEndTime     string                  `json:"visitEndTime"`
	VisitPurposeType int                     `json:"visitPurposeType"`
	VisitPurpose     string                  `json:"visitPurpose,omitempty"`
	VisitorInfoList  []HikVisitorInfoWrapper `json:"visitorInfoList,omitempty"`
}

// HikPrivilegeGroupPersonItem represents a person/visitor ID in privilege group assignment
type HikPrivilegeGroupPersonItem struct {
	ID string `json:"id"`
}

// HikPrivilegeGroupAddPersonsRequest maps to POST /artemis/api/acs/v1/privilege/group/single/addPersons
type HikPrivilegeGroupAddPersonsRequest struct {
	PrivilegeGroupID string                        `json:"privilegeGroupId"`
	Type             int                           `json:"type"` // 1 = access control (employee), 2 = visitor
	List             []HikPrivilegeGroupPersonItem `json:"list"`
}

// HikVisitorRegisterRecordRequest maps to POST /artemis/api/visitor/v1/register/getVistorRegisterRecord
type HikVisitorRegisterRecordRequest struct {
	PageNo         int    `json:"pageNo"`
	PageSize       int    `json:"pageSize"`
	VisitStartTime string `json:"visitStartTime"`
	VisitEndTime   string `json:"visitEndTime"`
	VisitorName    string `json:"visitorName,omitempty"`
	CertificateNo  string `json:"certificateNo,omitempty"`
	VisitorStatus  string `json:"visitorStatus,omitempty"` // "0" = Checked in
	SortField      string `json:"sortField"`               // "visitingTime"
	OrderType      string `json:"orderType"`               // "0" = asc, "1" = desc
}

// HikVisitorRegisterRecordResult is returned by /visitor/v1/register/getVistorRegisterRecord
type HikVisitorRegisterRecordResult struct {
	TotalNum  int                            `json:"totalNum"`
	PageIndex int                            `json:"pageIndex"`
	PageSize  int                            `json:"pageSize"`
	List      []HikVisitorRegisterRecordItem `json:"list"`
}

type HikVisitorRegisterBaseInfo struct {
	VisitorID      string `json:"visitorId"`
	VisitStartTime string `json:"visitStartTime"`
	VisitEndTime   string `json:"visitEndTime"`
	FullName       string `json:"fullName"`
	CertificateNo  string `json:"certificateNo"`
	SmallPhotoURL  string `json:"smallPhotoUrl,omitempty"`
}

type HikVisitorRegisterRecordItem struct {
	RecordID        string                      `json:"recordId"`
	RegisterTime    string                      `json:"registerTime"`
	VisitorStatus   any                         `json:"visitorStatus"`
	VisitorBaseInfo *HikVisitorRegisterBaseInfo `json:"visitorBaseInfo,omitempty"`
}
