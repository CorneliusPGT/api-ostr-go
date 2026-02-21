package model

import "time"

type DeleteMode string

const (
	Cascade  DeleteMode = "cascade"
	Reassign DeleteMode = "reassign"
)

type Department struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	ParentID  *int      `json:"parent_id"`
	CreatedAt time.Time `json:"created_at"`
}

type DepartmentTree struct {
	Department
	Employees []Employee       `json:"employees,omitempty"`
	Children  []DepartmentTree `json:"children,omitempty"`
}
