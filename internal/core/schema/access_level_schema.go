package schema

// AccessLevelSearchQuery maps query parameters for listing HikCentral Access Levels
type AccessLevelSearchQuery struct {
	PaginationQuery
	Type   int    `form:"type"`   // 1 = Access Control, 2 = Visitor (default 2)
	Search string `form:"search"` // Optional client-side filter by name or ID
}

// SetDefaults applies pagination and type defaults
func (q *AccessLevelSearchQuery) SetDefaults() {
	q.PaginationQuery.SetDefaults()
	if q.Type != 1 && q.Type != 2 {
		q.Type = 2 // Default to Visitor Access Levels
	}
}

// AccessLevelElementInfo represents a door/device inside an Access Level
type AccessLevelElementInfo struct {
	ID          int    `json:"id"`
	ElementType int    `json:"elementType"`
	Name        string `json:"name"`
	AreaName    string `json:"areaName,omitempty"`
	AreaID      int    `json:"areaId,omitempty"`
}

// AccessLevelInfo represents a client-friendly Access Level item
type AccessLevelInfo struct {
	PrivilegeGroupID   string                   `json:"privilegeGroupId" example:"1"`
	PrivilegeGroupName string                   `json:"privilegeGroupName" example:"test-ACCESS-LEVEL"`
	Description        string                   `json:"description,omitempty"`
	IsDefault          int                      `json:"isDefault"`
	ScheduleCode       string                   `json:"scheduleCode,omitempty"`
	ScheduleName       string                   `json:"scheduleName,omitempty"`
	Elements           []AccessLevelElementInfo `json:"elements,omitempty"`
}

// --- Official HikCentral Pro POST /artemis/api/acs/v1/privilege/group Schemas ---

type HikPrivilegeGroupListRequest struct {
	PageNo   int `json:"pageNo"`
	PageSize int `json:"pageSize"`
	Type     int `json:"type"` // 1 = Access Control, 2 = Visitor
}

type HikPrivilegeGroupListResult struct {
	Total    int                      `json:"total"`
	PageNo   int                      `json:"pageNo"`
	PageSize int                      `json:"pageSize"`
	List     []HikPrivilegeGroupItem  `json:"list"`
}

type HikPrivilegeGroupItem struct {
	PrivilegeGroupID   string                        `json:"privilegeGroupId"`
	PrivilegeGroupName string                        `json:"privilegeGroupName"`
	Description        string                        `json:"description"`
	IsDefault          int                           `json:"isDefault"`
	TimeSchedule       *HikPrivilegeTimeSchedule     `json:"timeSchedule,omitempty"`
	ElementList        []HikPrivilegeElementWrapper  `json:"ElementList,omitempty"`
}

type HikPrivilegeTimeSchedule struct {
	IndexCode string `json:"indexCode"`
	Name      string `json:"name"`
}

type HikPrivilegeElementWrapper struct {
	Element *HikPrivilegeElement `json:"Element,omitempty"`
}

type HikPrivilegeElement struct {
	ID       int                          `json:"ID"`
	BaseInfo *HikPrivilegeElementBaseInfo `json:"BaseInfo,omitempty"`
}

type HikPrivilegeElementBaseInfo struct {
	ElementType int    `json:"ElementType"`
	Name        string `json:"Name"`
	AreaName    string `json:"AreaName"`
	AreaID      int    `json:"AreaID"`
}
