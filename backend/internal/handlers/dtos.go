package handlers

// ZapierLeadDTO models the expected JSON payload from Zapier Tables.
type ZapierLeadDTO struct {
    ZapierRecordID string `json:"Zapier_Record_ID"`
    NameSurname    string `json:"Name_Surname"`
    PhoneNumber    string `json:"Phone_Number"`
    Email          string `json:"Email"`
    LeadType       string `json:"Lead_Type"`
    CampaignName   string `json:"Campaign_Name"`
    Adset          string `json:"Adset"`
    ProjeAdi       string `json:"ProjeAdi"`
}
