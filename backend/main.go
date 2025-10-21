package main

import (
    "log"
    "os"

    "github.com/gin-gonic/gin"
    "github.com/gin-contrib/cors"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"

    "leadgo/backend/internal/models"
    "leadgo/backend/internal/repository"
    "leadgo/backend/internal/services"
    "leadgo/backend/internal/handlers"
    "leadgo/backend/internal/middleware"
)

func main() {
    // --- Database Connection ---
    dsn := os.Getenv("DATABASE_URL")
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatal("Failed to connect to database")
    }

    // --- Auto-Migration ---
    log.Println("Running database migrations...")
    err = db.AutoMigrate(&models.Project{}, &models.Personnel{}, &models.LeadStatus{}, &models.Lead{}, &models.LeadHistory{}, &models.AssignmentRule{}, &models.User{})
    if err != nil {
        log.Fatal("Failed to migrate database")
    }
    log.Println("Database migration completed.")

    // --- Seed default LeadStatus values (if empty) ---
    if err := seedLeadStatuses(db); err != nil {
        log.Fatalf("Failed to seed lead statuses: %v", err)
    }

    // --- Ensure full-text search infrastructure for leads ---
    if err := ensureLeadsFullTextIndex(db); err != nil {
        log.Fatalf("Failed to ensure full-text index for leads: %v", err)
    }

    // --- Server Setup ---
    r := gin.Default()

    // Configure CORS for frontend development
    r.Use(cors.New(cors.Config{
        AllowOrigins:     []string{"http://localhost:3000", "http://127.0.0.1:3000"},
        AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
        ExposeHeaders:    []string{"Content-Length"},
        AllowCredentials: true,
    }))

    // Initialize repository, service and handlers
    leadRepo := repository.NewLeadRepository(db)
    leadHistoryRepo := repository.NewLeadHistoryRepository(db)
    projectRepo := repository.NewProjectRepository(db)
    personnelRepo := repository.NewPersonnelRepository(db)
    leadSvc := services.NewLeadService(leadRepo, leadHistoryRepo)
    // Assignment rules
    assignmentRuleRepo := repository.NewAssignmentRuleRepository(db)
    assignmentSvc := services.NewAssignmentService(assignmentRuleRepo, leadSvc)
    leadHandler := handlers.NewLeadHandler(leadSvc)
    webhookHandler := handlers.NewWebhookHandler(leadSvc, projectRepo, assignmentSvc)
    assignmentRuleHandler := handlers.NewAssignmentRuleHandler(assignmentSvc)
    analyticsHandler := handlers.NewAnalyticsHandler(leadSvc)
    lookupHandler := handlers.NewLookupHandler(projectRepo, personnelRepo)

    // Users & auth
    userRepo := repository.NewUserRepository(db)
    userSvc := services.NewUserService(userRepo)
    jwtSecret := os.Getenv("JWT_SECRET")
    if jwtSecret == "" {
        log.Println("WARNING: JWT_SECRET is not set; using insecure default")
        jwtSecret = "devsecret"
    }
    authSvc := services.NewAuthService(userRepo, jwtSecret)
    authHandler := handlers.NewAuthHandler(authSvc, userSvc)
    userHandler := handlers.NewUserHandler(userSvc, authSvc)

    r.GET("/ping", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "message": "pong",
        })
    })

    api := r.Group("/api/v1")
    {
        // Public endpoints
        api.POST("/auth/register", authHandler.Register)
        api.POST("/auth/login", authHandler.Login)

        api.POST("/leads", leadHandler.CreateLead)
        api.GET("/leads", leadHandler.GetLeads)
        api.GET("/leads/:id", leadHandler.GetLeadByID)
        api.PUT("/leads/:id", leadHandler.UpdateLead)
        api.GET("/leads/:id/history", leadHandler.GetLeadHistory)
    api.POST("/webhooks/zapier", webhookHandler.HandleZapierWebhook)
    api.GET("/lookups/projects", lookupHandler.GetProjects)
    api.GET("/lookups/personnel", lookupHandler.GetPersonnel)

    // Analytics
    api.GET("/analytics/status-distribution", analyticsHandler.GetStatusDistribution)
    api.GET("/analytics/lead-flow-over-time", analyticsHandler.GetLeadFlowOverTime)

        // Admin-only endpoints
        adminGroup := api.Group("/", middleware.AuthMiddleware(authSvc), middleware.RequireRole("admin"))
        adminGroup.GET("/assignment-rules", assignmentRuleHandler.GetRules)
        adminGroup.POST("/assignment-rules", assignmentRuleHandler.CreateRule)
        adminGroup.GET("/assignment-rules/:id", assignmentRuleHandler.GetRuleByID)
        adminGroup.PUT("/assignment-rules/:id", assignmentRuleHandler.UpdateRule)
        adminGroup.DELETE("/assignment-rules/:id", assignmentRuleHandler.DeleteRule)

        // User management (admin-only)
        adminGroup.GET("/users", userHandler.GetUsers)
        adminGroup.POST("/users", userHandler.CreateUser)
        adminGroup.GET("/users/:id", userHandler.GetUserByID)
        adminGroup.PUT("/users/:id", userHandler.UpdateUser)
        adminGroup.DELETE("/users/:id", userHandler.DeleteUser)
    }

    r.Run(":8088")
}

// seedLeadStatuses inserts default LeadStatus rows if the table is empty.
func seedLeadStatuses(db *gorm.DB) error {
    var count int64
    if err := db.Model(&models.LeadStatus{}).Count(&count).Error; err != nil {
        return err
    }
    if count > 0 {
        log.Println("Lead statuses already present, skipping seeding.")
        return nil
    }

    statuses := []models.LeadStatus{
        {Name: "Aranmayan Lead", ColorHex: "#9CA3AF"},
        {Name: "Bilgi Verildi - Tekrar Aranacak", ColorHex: "#F59E0B"},
        {Name: "Olumsuz", ColorHex: "#EF4444"},
        {Name: "Satış", ColorHex: "#10B981"},
        {Name: "Potansiyel Takipte", ColorHex: "#3B82F6"},
    }

    if err := db.Create(&statuses).Error; err != nil {
        return err
    }

    log.Printf("Seeded %d lead statuses.", len(statuses))
    return nil
}

// ensureLeadsFullTextIndex sets up the search_vector column, trigger function, trigger, and GIN index for fast full-text search.
func ensureLeadsFullTextIndex(db *gorm.DB) error {
    // Add search_vector column if missing
    if err := db.Exec(`ALTER TABLE leads ADD COLUMN IF NOT EXISTS search_vector tsvector`).Error; err != nil {
        return err
    }

    // Create or replace the trigger function that updates search_vector
    if err := db.Exec(`
        CREATE OR REPLACE FUNCTION leads_search_vector_update() RETURNS trigger AS $$
        begin
            -- Weight name_surname higher (A) and email/phone lower (B)
            new.search_vector := setweight(to_tsvector('simple', coalesce(new.name_surname, '')), 'A') || 
                                 setweight(to_tsvector('simple', coalesce(new.email, '') || ' ' || coalesce(new.phone_number, '')), 'B');
            return new;
        end
        $$ LANGUAGE plpgsql;
    `).Error; err != nil {
        return err
    }

    // Create trigger if not exists
    if err := db.Exec(`
        DO $$
        BEGIN
            IF NOT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'trg_leads_search_vector_update') THEN
                CREATE TRIGGER trg_leads_search_vector_update
                BEFORE INSERT OR UPDATE ON leads
                FOR EACH ROW EXECUTE FUNCTION leads_search_vector_update();
            END IF;
        END
        $$;
    `).Error; err != nil {
        return err
    }

    // Populate existing rows (in case they were created prior to adding trigger)
    if err := db.Exec(`UPDATE leads SET search_vector = setweight(to_tsvector('simple', coalesce(name_surname, '')), 'A') || setweight(to_tsvector('simple', coalesce(email, '') || ' ' || coalesce(phone_number, '')), 'B') WHERE search_vector IS NULL OR search_vector = '';`).Error; err != nil {
        return err
    }

    // Create GIN index for fast search
    if err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_leads_search_vector ON leads USING GIN (search_vector);`).Error; err != nil {
        return err
    }

    return nil
}
