package models

import "time"

// Lead represents a sales lead / contact record.
type Lead struct {
    ID                 uint       `gorm:"primaryKey" json:"id"`
    ZapierRecordID     string     `gorm:"size:255;uniqueIndex" json:"zapier_record_id"`
    NameSurname        string     `gorm:"size:255" json:"name_surname"`
    PhoneNumber        string     `gorm:"size:50" json:"phone_number"`
    Email              string     `gorm:"size:255" json:"email"`
    LeadType           string     `gorm:"size:100" json:"lead_type"`
    CampaignName       string     `gorm:"size:255" json:"campaign_name"`
    Adset              string     `gorm:"size:255" json:"adset"`

    ProjectID          uint       `gorm:"not null;index" json:"project_id"`
    Project            Project    `gorm:"foreignKey:ProjectID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"project,omitempty"`

    AssignedPersonnelID *uint      `gorm:"index" json:"assigned_personnel_id"`
    AssignedPersonnel   *Personnel `gorm:"foreignKey:AssignedPersonnelID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"assigned_personnel,omitempty"`

    StatusID           *uint      `gorm:"index" json:"status_id"`
    Status             *LeadStatus `gorm:"foreignKey:StatusID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"status,omitempty"`

    CreatedAt          time.Time  `json:"created_at"`
    UpdatedAt          time.Time  `json:"updated_at"`
    // search_vector is a Postgres tsvector for full-text search across name, phone, email
    SearchVector        string     `gorm:"type:tsvector;column:search_vector" json:"-"`
    // relevance_score is a computed ts_rank value returned by queries when searching.
    // Read-only and ignored by AutoMigrate (-:migration) so it does not create a DB column.
    RelevanceScore      float64    `gorm:"column:relevance_score;->;-:migration" json:"relevance_score,omitempty"`
}
