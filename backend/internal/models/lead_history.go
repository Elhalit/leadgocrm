package models

import "time"

// LeadHistory represents an audit record for changes to a Lead.
type LeadHistory struct {
    ID                       uint       `gorm:"primaryKey" json:"id"`
    LeadID                   uint       `gorm:"index;not null" json:"lead_id"`
    OldStatusID              *uint      `json:"old_status_id"`
    OldStatus                *LeadStatus `gorm:"foreignKey:OldStatusID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"old_status,omitempty"`
    NewStatusID              *uint      `json:"new_status_id"`
    NewStatus                *LeadStatus `gorm:"foreignKey:NewStatusID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"new_status,omitempty"`
    OldAssignedPersonnelID   *uint      `json:"old_assigned_personnel_id"`
    OldAssignedPersonnel     *Personnel  `gorm:"foreignKey:OldAssignedPersonnelID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"old_assigned_personnel,omitempty"`
    NewAssignedPersonnelID   *uint      `json:"new_assigned_personnel_id"`
    NewAssignedPersonnel     *Personnel  `gorm:"foreignKey:NewAssignedPersonnelID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"new_assigned_personnel,omitempty"`
    ChangedBy                string     `gorm:"size:255" json:"changed_by"`
    Timestamp                time.Time  `gorm:"autoCreateTime" json:"timestamp"`
}
