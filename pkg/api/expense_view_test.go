package api

import (
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func TestBuildExpenseViewSummary(t *testing.T) {
	expense := func(categoryId int64, accountId int64, amount int64) *models.TransactionTotalAmount {
		return &models.TransactionTotalAmount{Type: models.TRANSACTION_DB_TYPE_EXPENSE, CategoryId: categoryId, AccountId: accountId, Amount: big.NewInt(amount)}
	}

	response := buildExpenseViewSummary(&expenseViewData{
		currency:  "USD",
		yearMonth: 202701,
		accounts:  []*models.Account{{AccountId: 1, Currency: "USD"}, {AccountId: 2, Currency: "AED"}, {AccountId: 3, Currency: "EUR"}},
		categories: []*models.TransactionCategory{
			{CategoryId: 10, Name: "Food"},
			{CategoryId: 11, Name: "Groceries", ParentCategoryId: 10},
			{CategoryId: 20, Name: "Rent"},
			{CategoryId: 30, Name: "Other"},
			{CategoryId: 40, Name: "Unused"},
		},
		budgets: []*models.TransactionCategoryBudget{
			{CategoryId: 10, StartYearMonth: 202610, Amount: 5000},
			{CategoryId: 10, StartYearMonth: 202612, Amount: 6000},
			{CategoryId: 20, StartYearMonth: 202610, Amount: 10000},
			{CategoryId: 30, StartYearMonth: 202702, Amount: 999},
		},
		current: []*models.TransactionTotalAmount{
			expense(11, 1, 1000),
			expense(11, 2, 3673),
			expense(20, 1, 10000),
			expense(30, 1, 700),
			expense(30, 3, 500), // no rate
			{Type: models.TRANSACTION_DB_TYPE_INCOME, CategoryId: 11, AccountId: 1, Amount: big.NewInt(9999)},
		},
		previous: []*models.TransactionTotalAmount{expense(11, 1, 2500)},
		rates:    map[string]string{"USD": "1", "AED": "3.6725"},
	})

	assert.Equal(t, int64(12700), response.Total)
	assert.Equal(t, int64(2500), response.PreviousTotal)
	assert.Equal(t, int64(16000), response.BudgetTotal)
	assert.Equal(t, int64(12000), response.BudgetedSpent)
	assert.Equal(t, int64(700), response.UnbudgetedSpent)
	assert.True(t, response.Incomplete)
	assert.Equal(t, []*models.ExpenseViewCategory{
		{Name: "Rent", Spent: 10000, Budget: 10000},
		{Name: "Food", Spent: 2000, Budget: 6000},
		{Name: "Other", Spent: 700, Budget: 0},
	}, response.Categories)
}

func TestSetExpenseViewTexts(t *testing.T) {
	response := &models.ExpenseViewResponse{Currency: "USD", Total: 123456789, PreviousTotal: 259000, BudgetTotal: 230000, BudgetedSpent: 219000}
	setExpenseViewTexts(response, time.December)

	assert.Equal(t, "$1,234,568", response.TotalText)
	assert.Equal(t, "December: $2,590", response.PreviousText)
	assert.Equal(t, "$110 left of $2,300 budgets", response.BudgetText)
}

func TestSetExpenseViewTexts_NegativeAndIncomplete(t *testing.T) {
	response := &models.ExpenseViewResponse{Currency: "USD", Total: -12345, PreviousTotal: -49, Incomplete: true}
	setExpenseViewTexts(response, time.December)

	assert.Equal(t, "-$123 (incomplete)", response.TotalText)
	assert.Equal(t, "December: $0 (incomplete)", response.PreviousText)
	assert.Equal(t, "No budgets (incomplete)", response.BudgetText)
}
