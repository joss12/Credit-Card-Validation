package seed

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func SeedBINProfiles(ctx context.Context, db *pgxpool.Pool) error {
	_, err := db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS bin_profiles (
			id BIGSERIAL PRIMARY KEY,
			bin_prefix VARCHAR(8) NOT NULL UNIQUE,
			bank_name TEXT NOT NULL,
			country_name TEXT NOT NULL,
			country_iso_code VARCHAR(2) NOT NULL,
			currency VARCHAR(3) NOT NULL,
			brand TEXT NOT NULL,
			card_type TEXT NOT NULL,
			risk_level TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`)
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `
    INSERT INTO bin_profiles (
        bin_prefix,
        bank_name,
        country_name,
        country_iso_code,
        currency,
        brand,
        card_type,
        risk_level
    )
    VALUES
        ('621100', 'Gabon National Demo Bank', 'Gabon', 'GA', 'XAF', 'Visa', 'credit', 'medium'),
        ('497200', 'Banque Française Demo', 'France', 'FR', 'EUR', 'Mastercard', 'debit', 'low'),
        ('400111', 'Han River Demo Bank', 'South Korea', 'KR', 'KRW', 'Visa', 'debit', 'low'),
        ('378734', 'Sakura Demo Finance', 'Japan', 'JP', 'JPY', 'American Express', 'credit', 'low'),
        ('424242', 'Liberty Demo Bank', 'United States', 'US', 'USD', 'Visa', 'credit', 'low'),
        ('510510', 'Maple Demo Credit Union', 'Canada', 'CA', 'CAD', 'Mastercard', 'credit', 'low'),
        ('491761', 'Albion Demo Bank', 'United Kingdom', 'GB', 'GBP', 'Visa', 'credit', 'low'),
        ('535825', 'Rhein Demo Financial', 'Germany', 'DE', 'EUR', 'Mastercard', 'debit', 'low'),
        ('450875', 'Southern Cross Demo Bank', 'Australia', 'AU', 'AUD', 'Visa', 'credit', 'low'),
        ('526219', 'Lion City Demo Bank', 'Singapore', 'SG', 'SGD', 'Mastercard', 'credit', 'medium'),
        ('371449', 'American Express Demo Bank', 'United States', 'US', 'USD', 'American Express', 'credit', 'low'),
        ('555555', 'Mastercard Demo Bank', 'United States', 'US', 'USD', 'Mastercard', 'credit', 'low'),
        ('353011', 'JCB Demo Bank', 'Japan', 'JP', 'JPY', 'JCB', 'credit', 'low'),
        ('601111', 'Discover Demo Bank', 'United States', 'US', 'USD', 'Discover', 'credit', 'low')
    ON CONFLICT (bin_prefix) DO UPDATE SET
        bank_name = EXCLUDED.bank_name,
        country_name = EXCLUDED.country_name,
        country_iso_code = EXCLUDED.country_iso_code,
        currency = EXCLUDED.currency,
        brand = EXCLUDED.brand,
        card_type = EXCLUDED.card_type,
        risk_level = EXCLUDED.risk_level;
`)
	if err != nil {
		return err
	}

	log.Println("BIN profiles table ready and seeded")
	return nil
}
