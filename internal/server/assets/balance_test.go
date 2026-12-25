package assets

import (
	"testing"
	"time"

	"github.com/ananthakumaran/paisa/internal/config"
	"github.com/ananthakumaran/paisa/internal/model"
	"github.com/ananthakumaran/paisa/internal/model/posting"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestBalanceUnits(t *testing.T) {
	require.NoError(t, config.LoadConfig([]byte(`{"journal_path":"main.ledger","db_path":"paisa.db","default_currency":"EUR"}`), ""))

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })
	model.AutoMigrate(db)

	const account = "Assets:Equity:Stock"
	entry := func(day int, account, commodity string, quantity, amount int64) posting.Posting {
		return posting.Posting{
			Date:      time.Date(2022, 1, day, 0, 0, 0, 0, time.UTC),
			Account:   account,
			Commodity: commodity,
			Quantity:  decimal.NewFromInt(quantity),
			Amount:    decimal.NewFromInt(amount),
		}
	}

	for name, sale := range map[string]posting.Posting{
		"capital gains in default currency": entry(2, "Income:CapitalGains:Equity:Stock", "EUR", -10, -10),
		"capital gains in another currency": entry(2, "Income:CapitalGains:Equity:Stock", "USD", -12, -10),
		"cash in the same account":          entry(2, account, "EUR", 60, 60),
	} {
		t.Run(name, func(t *testing.T) {
			breakdowns := ComputeBreakdowns(db, []posting.Posting{
				entry(1, account, "TEST_STOCK", 10, 100),
				entry(2, account, "TEST_STOCK", -5, -50),
				sale,
				entry(3, account, "TEST_STOCK", 2, 24),
			}, true)

			require.Equal(t, "7", breakdowns[account].BalanceUnits.String())
		})
	}
}
