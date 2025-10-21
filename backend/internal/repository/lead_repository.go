package repository

import (
    "fmt"
    "leadgo/backend/internal/models"

    "gorm.io/gorm"
    "gorm.io/gorm/clause"
)

// LeadRepository handles DB operations for Lead entities.
type LeadRepository struct {
    db *gorm.DB
}

// NewLeadRepository creates a new LeadRepository with the provided gorm.DB.
func NewLeadRepository(db *gorm.DB) *LeadRepository {
    return &LeadRepository{db: db}
}

// CreateLead inserts a new Lead record into the database.
func (r *LeadRepository) CreateLead(lead *models.Lead) (*models.Lead, error) {
    if err := r.db.Create(lead).Error; err != nil {
        return nil, err
    }
    // Reload created lead with relations
    var created models.Lead
    if err := r.db.Preload("Project").Preload("AssignedPersonnel").Preload("Status").First(&created, lead.ID).Error; err != nil {
        return nil, err
    }
    return &created, nil
}

// GetLeads returns all leads with related entities preloaded.
func (r *LeadRepository) GetLeads() ([]models.Lead, error) {
    var leads []models.Lead
    if err := r.db.Preload("Project").Preload("AssignedPersonnel").Preload("Status").Find(&leads).Error; err != nil {
        return nil, err
    }
    return leads, nil
}

// GetLeadsPaginated returns leads with pagination and optional filtering by assigned personnel.
func (r *LeadRepository) GetLeadsPaginated(page int, pageSize int, assignedPersonnelID *uint, sortBy string, sortOrder string, search string) ([]models.Lead, int64, error) {
    if page < 1 {
        page = 1
    }
    if pageSize <= 0 {
        pageSize = 10
    }

    // Count total records matching filters
    countDB := r.db.Model(&models.Lead{})
    if assignedPersonnelID != nil {
        countDB = countDB.Where("assigned_personnel_id = ?", *assignedPersonnelID)
    }
    if search != "" {
        // Use full-text search against search_vector
        countDB = countDB.Where("search_vector @@ plainto_tsquery('simple', ?)", search)
    }
    var total int64
    if err := countDB.Count(&total).Error; err != nil {
        return nil, 0, err
    }

    // Query with preloads, search, sort and pagination
    query := r.db.Preload("Project").Preload("AssignedPersonnel").Preload("Status").Model(&models.Lead{})
    if assignedPersonnelID != nil {
        query = query.Where("assigned_personnel_id = ?", *assignedPersonnelID)
    }
    if search != "" {
        query = query.Where("search_vector @@ plainto_tsquery('simple', ?)", search)
        // Select relevance score for each row so it can be returned in JSON
        query = query.Select("leads.*, ts_rank(search_vector, plainto_tsquery('simple', ?)) AS relevance_score", search)
    }

    // Validate sortBy and sortOrder to prevent SQL injection and support relevance
    allowed := map[string]string{
        "created_at": "created_at",
        "name_surname": "name_surname",
        "email": "email",
        "phone_number": "phone_number",
        "relevance": "relevance",
    }
    // If relevance sort requested and search present, order by ts_rank
    if sortBy == "relevance" && search != "" {
        // Order by rank of the search_vector against the search query using a parameterized expression
        query = query.Order(clause.Expr{SQL: "ts_rank(search_vector, plainto_tsquery('simple', ?)) DESC", Vars: []interface{}{search}})
    } else {
        col, ok := allowed[sortBy]
        if !ok || col == "relevance" {
            col = "created_at"
        }
        order := "DESC"
        if sortOrder == "asc" || sortOrder == "ASC" {
            order = "ASC"
        }
        query = query.Order(fmt.Sprintf("%s %s", col, order))
    }

    offset := (page - 1) * pageSize
    var leads []models.Lead
    if err := query.Limit(pageSize).Offset(offset).Find(&leads).Error; err != nil {
        return nil, 0, err
    }
    return leads, total, nil
}

// GetLeadByID finds a single lead by its primary key and preloads relations.
func (r *LeadRepository) GetLeadByID(id uint) (*models.Lead, error) {
    var lead models.Lead
    if err := r.db.Preload("Project").Preload("AssignedPersonnel").Preload("Status").First(&lead, id).Error; err != nil {
        return nil, err
    }
    return &lead, nil
}

// StatusCount represents a simple aggregation of lead counts by status name.
type StatusCount struct {
    Name  string `json:"name"`
    Count int64  `json:"count"`
}

// TimeSeriesPoint represents a date-based aggregation value.
type TimeSeriesPoint struct {
    Date  string `json:"date" gorm:"column:date"`
    Count int64  `json:"count" gorm:"column:count"`
}

// GetStatusDistribution returns counts of leads grouped by status name.
func (r *LeadRepository) GetStatusDistribution() ([]StatusCount, error) {
    var out []StatusCount
    sql := `SELECT COALESCE(ls.name, 'Unknown') AS name, COUNT(l.id) AS count
            FROM leads l
            LEFT JOIN lead_statuses ls ON l.status_id = ls.id
            GROUP BY name
            ORDER BY count DESC`
    if err := r.db.Raw(sql).Scan(&out).Error; err != nil {
        return nil, err
    }
    return out, nil
}

// GetLeadFlowOverTime returns counts of leads aggregated by the requested interval (day/week/month).
func (r *LeadRepository) GetLeadFlowOverTime(interval string) ([]TimeSeriesPoint, error) {
    var out []TimeSeriesPoint
    // Validate interval and map to date_trunc keyword
    var trunc string
    switch interval {
    case "week":
        trunc = "week"
    case "month":
        trunc = "month"
    default:
        trunc = "day"
    }
    sql := fmt.Sprintf(`SELECT date_trunc('%s', created_at)::date AS date, COUNT(*) AS count
        FROM leads
        GROUP BY date
        ORDER BY date ASC`, trunc)
    if err := r.db.Raw(sql).Scan(&out).Error; err != nil {
        return nil, err
    }
    return out, nil
}

// UpdateLead updates a lead record using Save and returns the updated lead with relations preloaded.
func (r *LeadRepository) UpdateLead(lead *models.Lead) (*models.Lead, error) {
    if err := r.db.Save(lead).Error; err != nil {
        return nil, err
    }
    // Reload with relations
    var updated models.Lead
    if err := r.db.Preload("Project").Preload("AssignedPersonnel").Preload("Status").First(&updated, lead.ID).Error; err != nil {
        return nil, err
    }
    return &updated, nil
}

// FindByZapierRecordID looks up a lead by its ZapierRecordID and preloads relations.
func (r *LeadRepository) FindByZapierRecordID(zid string) (*models.Lead, error) {
    var lead models.Lead
    if err := r.db.Preload("Project").Preload("AssignedPersonnel").Preload("Status").Where("zapier_record_id = ?", zid).First(&lead).Error; err != nil {
        return nil, err
    }
    return &lead, nil
}
