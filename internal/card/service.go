package card

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

func (s *Service) ListBINProfiles(ctx context.Context) ([]BINProfile, error) {
	rows, err := s.db.Query(ctx, `
		SELECT
			id,
			bin_prefix,
			bank_name,
			country_name,
			country_iso_code,
			currency,
			brand,
			card_type,
			risk_level,
			created_at
		FROM bin_profiles
		ORDER BY country_name ASC;
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	profiles := []BINProfile{}

	for rows.Next() {
		var profile BINProfile

		err := rows.Scan(
			&profile.ID,
			&profile.BINPrefix,
			&profile.BankName,
			&profile.Country.Name,
			&profile.Country.ISOCode,
			&profile.Country.Currency,
			&profile.Brand,
			&profile.CardType,
			&profile.RiskLevel,
			&profile.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		profiles = append(profiles, profile)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return profiles, nil
}

func (s *Service) GetBINProfileByPrefix(ctx context.Context, bin string) (*BINProfile, error) {
	var profile BINProfile

	err := s.db.QueryRow(ctx, `
		SELECT
			id,
			bin_prefix,
			bank_name,
			country_name,
			country_iso_code,
			currency,
			brand,
			card_type,
			risk_level,
			created_at
		FROM bin_profiles
		WHERE bin_prefix = $1;
	`, bin).Scan(
		&profile.ID,
		&profile.BINPrefix,
		&profile.BankName,
		&profile.Country.Name,
		&profile.Country.ISOCode,
		&profile.Country.Currency,
		&profile.Brand,
		&profile.CardType,
		&profile.RiskLevel,
		&profile.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("BIN profile not found")
	}

	return &profile, nil
}


func (s *Service) ValidateCard(ctx context.Context, req ValidateCardRequest) (*ValidateCardResponse, error) {
	start := time.Now()

	bin := extractBIN(req.CardNumber)

	var profile *BINProfile
	if bin != "" {
		foundProfile, err := s.GetBINProfileByPrefix(ctx, bin)
		if err == nil {
			profile = foundProfile
		}
	}

	luhnOK := luhnValid(req.CardNumber)
	expiryOK := validateExpiry(req.ExpiryMonth, req.ExpiryYear)

	brand := ""
	if profile != nil {
		brand = profile.Brand
	}

	cvvOK := validateCVV(req.CVV, brand)

	riskScore, riskLevel, reasons := calculateRiskScore(req, profile, luhnOK, expiryOK, cvvOK)

	valid := luhnOK && expiryOK && cvvOK && profile != nil
	approved := valid && riskScore < 70

	steps := []ValidationStep{
		{Name: "BIN lookup", Passed: profile != nil, Message: "BIN profile checked"},
		{Name: "Luhn check", Passed: luhnOK, Message: "Card number checksum validated"},
		{Name: "Expiry check", Passed: expiryOK, Message: "Expiry date checked"},
		{Name: "CVV check", Passed: cvvOK, Message: "CVV format checked"},
		{Name: "Risk scoring", Passed: riskScore < 70, Message: fmt.Sprintf("Risk score calculated: %d", riskScore)},
	}

	response := &ValidateCardResponse{
		Valid:      valid,
		Approved:   approved,
		MaskedCard: maskCardNumber(req.CardNumber),
		CardBrand:  brand,
		RiskScore:  riskScore,
		RiskLevel:  riskLevel,
		Reasons:    reasons,
		Steps:      steps,
		FakeTransaction: fakeTransaction(
			approved,
			time.Since(start).Milliseconds(),
		),
	}

	if profile != nil {
		response.BankName = profile.BankName
		response.IssuingCountry = profile.Country
		response.CountryMatch = strings.EqualFold(req.CountryISOCode, profile.Country.ISOCode)
	}

	if err := s.SaveValidationHistory(ctx, req, response); err != nil {
		return nil, err
	}

	return response, nil

}


func (s *Service) SaveValidationHistory(ctx context.Context, req ValidateCardRequest, res *ValidateCardResponse) error {
	reason := "Approved"

	if len(res.Reasons) > 0 {
		reason = strings.Join(res.Reasons, ";")
	}

	_, err := s.db.Exec(ctx, `
	INSERT INTO validations (
			cardholder_name,
			masked_card,
			bank_name,
			card_brand,
			country_name,
			country_iso_code,
			amount,
			valid,
			approved,
			risk_score,
			risk_level,
			reason,
			transaction_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);
		`,
	req.CardholderName,
		res.MaskedCard,
		res.BankName,
		res.CardBrand,
		res.IssuingCountry.Name,
		res.IssuingCountry.ISOCode,
		req.Amount,
		res.Valid,
		res.Approved,
		res.RiskScore,
		res.RiskLevel,
		reason,
		res.FakeTransaction.ID,
)
return err
}


func (s *Service) ListValidations(
	ctx context.Context,
	filters ValidationFilters,
) (*ValidationListResponse, error) {
	if filters.Limit <= 0 {
		filters.Limit = 20
	}

	if filters.Limit > 100 {
		filters.Limit = 100
	}

	if filters.Offset < 0 {
		filters.Offset = 0
	}

	searchPattern := "%" + filters.Search + "%"

	rows, err := s.db.Query(ctx, `
		SELECT
			id,
			cardholder_name,
			masked_card,
			COALESCE(bank_name, ''),
			COALESCE(card_brand, ''),
			COALESCE(country_name, ''),
			COALESCE(country_iso_code, ''),
			amount,
			valid,
			approved,
			risk_score,
			risk_level,
			COALESCE(reason, ''),
			COALESCE(transaction_id, ''),
			created_at
		FROM validations
		WHERE
			(
				$1 = ''
				OR cardholder_name ILIKE $2
				OR masked_card ILIKE $2
				OR bank_name ILIKE $2
				OR transaction_id ILIKE $2
			)
			AND (
				$3 = ''
				OR ($3 = 'approved' AND approved = true)
				OR ($3 = 'declined' AND approved = false)
			)
			AND ($4 = '' OR risk_level = $4)
			AND ($5 = '' OR country_iso_code = $5)
		ORDER BY created_at DESC
		LIMIT $6 OFFSET $7;
	`,
		filters.Search,
		searchPattern,
		filters.Status,
		filters.RiskLevel,
		filters.CountryCode,
		filters.Limit,
		filters.Offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]ValidationHistory, 0)

	for rows.Next() {
		var item ValidationHistory

		err := rows.Scan(
			&item.ID,
			&item.CardholderName,
			&item.MaskedCard,
			&item.BankName,
			&item.CardBrand,
			&item.CountryName,
			&item.CountryISOCode,
			&item.Amount,
			&item.Valid,
			&item.Approved,
			&item.RiskScore,
			&item.RiskLevel,
			&item.Reason,
			&item.TransactionID,
			&item.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	var total int64

	err = s.db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM validations
		WHERE
			(
				$1 = ''
				OR cardholder_name ILIKE $2
				OR masked_card ILIKE $2
				OR bank_name ILIKE $2
				OR transaction_id ILIKE $2
			)
			AND (
				$3 = ''
				OR ($3 = 'approved' AND approved = true)
				OR ($3 = 'declined' AND approved = false)
			)
			AND ($4 = '' OR risk_level = $4)
			AND ($5 = '' OR country_iso_code = $5);
	`,
		filters.Search,
		searchPattern,
		filters.Status,
		filters.RiskLevel,
		filters.CountryCode,
	).Scan(&total)
	if err != nil {
		return nil, err
	}

	return &ValidationListResponse{
		Items:  items,
		Total:  total,
		Limit:  filters.Limit,
		Offset: filters.Offset,
	}, nil
}



func (s *Service) GetDashboardStats(ctx context.Context)(*DashboardStats, error){
	var stats DashboardStats

	err := s.db.QueryRow(ctx, `
	SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE approved = true),
			COUNT(*) FILTER (WHERE approved = false),
			COALESCE(ROUND(AVG(risk_score), 2), 0)
		FROM validations;
	`).Scan(
		&stats.TotalValidations,
		&stats.Approved,
		&stats.Declined,
		&stats.AverageRiskScore,
	)
	if err != nil {
		return nil, err
	}

	if stats.TotalValidations > 0 {
		stats.ApprovalRate = float64(stats.Approved) / float64(stats.TotalValidations) * 100
	}

	_ = s.db.QueryRow(ctx,`
	SELECT COALESCE(country_name, '')
		FROM validations
		WHERE country_name IS NOT NULL AND country_name != ''
		GROUP BY country_name
		ORDER BY COUNT(*) DESC
		LIMIT 1;
	`).Scan(&stats.TopCountry)

	_ = s.db.QueryRow(ctx, `
	SELECT COALESCE(card_brand, '')
		FROM validations
		WHERE card_brand IS NOT NULL AND card_brand != ''
		GROUP BY card_brand
		ORDER BY COUNT(*) DESC
		LIMIT 1;
	`).Scan(&stats.TopBrand)

	return &stats, nil
}

func (s *Service) GetValidationByID(ctx context.Context, id int64)(*ValidationHistory, error){
	var item ValidationHistory

	err := s.db.QueryRow(ctx, `
	SELECT
			id,
			cardholder_name,
			masked_card,
			COALESCE(bank_name, ''),
			COALESCE(card_brand, ''),
			COALESCE(country_name, ''),
			COALESCE(country_iso_code, ''),
			amount,
			valid,
			approved,
			risk_score,
			risk_level,
			COALESCE(reason, ''),
			COALESCE(transaction_id, ''),
			created_at
		FROM validations
		WHERE id = $1;
	`, id).Scan(
		&item.ID,
		&item.CardholderName,
		&item.MaskedCard,
		&item.BankName,
		&item.CardBrand,
		&item.CountryName,
		&item.CountryISOCode,
		&item.Amount,
		&item.Valid,
		&item.Approved,
		&item.RiskScore,
		&item.RiskLevel,
		&item.Reason,
		&item.TransactionID,
		&item.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("validation not found")
	}

	return &item, nil
}


func(s *Service)DeleteValidationByID(ctx context.Context, id int64) error {
	result, err := s.db.Exec(ctx, `
	DELETE FROM validations
		WHERE id = $1;
	`, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("validation not found")
	}
	return nil
}

func (s *Service) ClearValidationHistory(ctx context.Context)(int64, error){
	result, err := s.db.Exec(ctx, `
	DELETE FROM validations;
	`)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected(), nil
}

func (s *Service) ExportValidations(ctx context.Context, filters ValidationFilters,)([]ValidationHistory, error){
	searchPattern := "%" + filters.Search + "%"

	rows, err := s.db.Query(ctx, `
	SELECT
			id,
			cardholder_name,
			masked_card,
			COALESCE(bank_name, ''),
			COALESCE(card_brand, ''),
			COALESCE(country_name, ''),
			COALESCE(country_iso_code, ''),
			amount,
			valid,
			approved,
			risk_score,
			risk_level,
			COALESCE(reason, ''),
			COALESCE(transaction_id, ''),
			created_at
		FROM validations
		WHERE
			(
				$1 = ''
				OR cardholder_name ILIKE $2
				OR masked_card ILIKE $2
				OR bank_name ILIKE $2
				OR transaction_id ILIKE $2
			)
			AND (
				$3 = ''
				OR ($3 = 'approved' AND approved = true)
				OR ($3 = 'declined' AND approved = false)
			)
			AND ($4 = '' OR risk_level = $4)
			AND ($5 = '' OR country_iso_code = $5)
		ORDER BY created_at DESC;
	`,
	filters.Search,
	searchPattern,
	filters.Status,
	filters.RiskLevel,
	filters.CountryCode,)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	validations := make([]ValidationHistory, 0)

	for rows.Next() {
		var item ValidationHistory

		err := rows.Scan(
			&item.ID,
			&item.CardholderName,
			&item.MaskedCard,
			&item.BankName,
			&item.CardBrand,
			&item.CountryName,
			&item.CountryISOCode,
			&item.Amount,
			&item.Valid,
			&item.Approved,
			&item.RiskScore,
			&item.RiskLevel,
			&item.Reason,
			&item.TransactionID,
			&item.CreatedAt,
		)

		if err != nil{
			return nil, err
		}

		validations = append(validations, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return validations, nil
}


