package card

import "time"

type BINProfile struct {
	ID        int64     `json:"id"`
	BINPrefix string    `json:"bin_prefix"`
	BankName  string    `json:"bank_name"`
	Country   Country   `json:"country"`
	Brand     string    `json:"brand"`
	CardType  string    `json:"card_type"`
	RiskLevel string    `json:"risk_level"`
	CreatedAt time.Time `json:"created_at"`
}

type Country struct {
	Name     string `json:"name"`
	ISOCode  string `json:"iso_code"`
	Currency string `json:"currency"`
}

type ValidateCardRequest struct {
	CardholderName string  `json:"cardholder_name"`
	CardNumber     string  `json:"card_number"`
	ExpiryMonth    int     `json:"expiry_month"`
	ExpiryYear     int     `json:"expiry_year"`
	CVV            string  `json:"cvv"`
	CountryISOCode string  `json:"country_iso_code"`
	Amount         float64 `json:"amount"`
}

type ValidationStep struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

type FakeTransaction struct {
	ID           string `json:"id"`
	Status       string `json:"status"`
	Processor    string `json:"processor"`
	ProcessingMS int64  `json:"processing_ms"`
}

type ValidateCardResponse struct {
	Valid           bool             `json:"valid"`
	Approved        bool             `json:"approved"`
	MaskedCard      string           `json:"masked_card"`
	CardBrand       string           `json:"card_brand"`
	BankName        string           `json:"bank_name"`
	IssuingCountry  Country          `json:"issuing_country"`
	CountryMatch    bool             `json:"country_match"`
	RiskScore       int              `json:"risk_score"`
	RiskLevel       string           `json:"risk_level"`
	Reasons         []string         `json:"reasons"`
	Steps           []ValidationStep `json:"steps"`
	FakeTransaction FakeTransaction  `json:"fake_transaction"`
}


type ValidationHistory struct {
	ID             int64     `json:"id"`
	CardholderName string    `json:"cardholder_name"`
	MaskedCard     string    `json:"masked_card"`
	BankName       string    `json:"bank_name"`
	CardBrand      string    `json:"card_brand"`
	CountryName    string    `json:"country_name"`
	CountryISOCode string    `json:"country_iso_code"`
	Amount         float64   `json:"amount"`
	Valid          bool      `json:"valid"`
	Approved       bool      `json:"approved"`
	RiskScore      int       `json:"risk_score"`
	RiskLevel      string    `json:"risk_level"`
	Reason         string    `json:"reason"`
	TransactionID  string    `json:"transaction_id"`
	CreatedAt      time.Time `json:"created_at"`
}


type DashboardStats struct {
	TotalValidations int64   `json:"total_validations"`
	Approved         int64   `json:"approved"`
	Declined         int64   `json:"declined"`
	ApprovalRate     float64 `json:"approval_rate"`
	AverageRiskScore float64 `json:"average_risk_score"`
	TopCountry       string  `json:"top_country"`
	TopBrand         string  `json:"top_brand"`
}

type ValidationFilters struct {
	Search string
	Status string
	RiskLevel string
	CountryCode string
	Limit int
	Offset int
}

type ValidationListResponse struct {
	Items  []ValidationHistory `json:"items"`
	Total  int64               `json:"total"`
	Limit  int                 `json:"limit"`
	Offset int                 `json:"offset"`
}




