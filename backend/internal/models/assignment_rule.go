package models

import "time"

// AssignmentRule defines how leads should be distributed to personnel.
type AssignmentRule struct {
    ID                 uint       `gorm:"primaryKey" json:"id"`
    ProjectID          uint       `gorm:"index;not null" json:"project_id"`
    Project            Project    `gorm:"foreignKey:ProjectID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"project,omitempty"`
    LeadType           string     `gorm:"size:100;not null" json:"lead_type"`
    PersonnelID        uint       `gorm:"not null;index" json:"personnel_id"`
    Personnel          Personnel  `gorm:"foreignKey:PersonnelID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"personnel,omitempty"`
    DistributionWeight int        `gorm:"default:1" json:"distribution_weight"`
    Active             bool       `gorm:"default:true" json:"active"`
    CreatedAt          time.Time  `json:"created_at"`
    UpdatedAt          time.Time  `json:"updated_at"`
}
