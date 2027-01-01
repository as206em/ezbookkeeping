package api

import (
	"math/big"
	"sort"
	"strconv"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/exchangerates"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

// the month of the expense view is decided by the server, so the view key cannot ask for other periods
var expenseViewTimezone = time.FixedZone("Asia/Dubai", 4*60*60)

// ExpenseViewApi represents the api of the read-only expense view
type ExpenseViewApi struct {
	ApiUsingConfig
	users        *services.UserService
	accounts     *services.AccountService
	categories   *services.TransactionCategoryService
	budgets      *services.TransactionCategoryBudgetService
	transactions *services.TransactionService
}

// Initialize an expense view api singleton instance
var (
	ExpenseView = &ExpenseViewApi{
		ApiUsingConfig: ApiUsingConfig{
			container: settings.Container,
		},
		users:        services.Users,
		accounts:     services.Accounts,
		categories:   services.TransactionCategories,
		budgets:      services.TransactionCategoryBudgets,
		transactions: services.Transactions,
	}
)

// SummaryHandler returns the current month expense summary of the configured user
func (a *ExpenseViewApi) SummaryHandler(c *core.WebContext) (any, *errs.Error) {
	user, err := a.users.GetUserByUsername(c, a.CurrentConfig().ExpenseViewUsername)

	if err != nil {
		log.Errorf(c, "[expense_view.SummaryHandler] failed to get the configured user, because %s", err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	if user.Disabled {
		log.Warnf(c, "[expense_view.SummaryHandler] the configured user \"uid:%d\" is disabled", user.Uid)
		return nil, errs.ErrUnauthorizedAccess
	}

	uid := user.Uid
	now := time.Now().In(expenseViewTimezone)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, expenseViewTimezone)
	previousStart := monthStart.AddDate(0, -1, 0)

	accounts, err := a.accounts.GetAllAccountsByUid(c, uid)

	if err != nil {
		log.Errorf(c, "[expense_view.SummaryHandler] failed to get accounts for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	categories, err := a.categories.GetAllCategoriesByUid(c, uid, models.CATEGORY_TYPE_EXPENSE, -1)

	if err != nil {
		log.Errorf(c, "[expense_view.SummaryHandler] failed to get categories for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	budgets, err := a.budgets.GetAllBudgetsByUid(c, uid)

	if err != nil {
		log.Errorf(c, "[expense_view.SummaryHandler] failed to get budgets for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	current, err := a.transactions.GetAccountsAndCategoriesTotalInflowAndOutflow(c, uid, monthStart.Unix(), monthStart.AddDate(0, 1, 0).Unix()-1, nil, false, "", core.MATCH_MODE_DEFAULT, expenseViewTimezone, false)

	if err != nil {
		log.Errorf(c, "[expense_view.SummaryHandler] failed to get expenses for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	previous, err := a.transactions.GetAccountsAndCategoriesTotalInflowAndOutflow(c, uid, previousStart.Unix(), monthStart.Unix()-1, nil, false, "", core.MATCH_MODE_DEFAULT, expenseViewTimezone, false)

	if err != nil {
		log.Errorf(c, "[expense_view.SummaryHandler] failed to get previous month expenses for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	// exchange rates are only needed when some account uses another currency
	rates := map[string]string{}

	for _, account := range accounts {
		if account.Currency == user.DefaultCurrency || account.Currency == "---" {
			continue
		}

		latest, err := exchangerates.Container.GetLatestExchangeRates(c, uid, a.CurrentConfig())

		if err != nil || latest == nil {
			log.Warnf(c, "[expense_view.SummaryHandler] failed to get exchange rates for user \"uid:%d\"", uid)
			break
		}

		rates[latest.BaseCurrency] = "1"

		for _, rate := range latest.ExchangeRates {
			if rate != nil {
				rates[rate.Currency] = rate.Rate
			}
		}

		break
	}

	response := buildExpenseViewSummary(&expenseViewData{
		currency:   user.DefaultCurrency,
		yearMonth:  int32(monthStart.Year()*100 + int(monthStart.Month())),
		accounts:   accounts,
		categories: categories,
		budgets:    budgets,
		current:    current,
		previous:   previous,
		rates:      rates,
	})
	response.Month = monthStart.Format("2006-01")
	response.PreviousMonth = previousStart.Format("2006-01")
	setExpenseViewTexts(response, previousStart.Month())

	c.Header("Cache-Control", "no-store")

	return response, nil
}

type expenseViewData struct {
	currency   string
	yearMonth  int32
	accounts   []*models.Account
	categories []*models.TransactionCategory
	budgets    []*models.TransactionCategoryBudget // ordered by start month ascending
	current    []*models.TransactionTotalAmount
	previous   []*models.TransactionTotalAmount
	rates      map[string]string
}

// buildExpenseViewSummary sums expenses into primary categories, the same way the budget report of the web app does
func buildExpenseViewSummary(data *expenseViewData) *models.ExpenseViewResponse {
	response := &models.ExpenseViewResponse{
		Currency:   data.currency,
		Categories: make([]*models.ExpenseViewCategory, 0),
	}

	currencies := make(map[int64]string, len(data.accounts))

	for _, account := range data.accounts {
		currencies[account.AccountId] = account.Currency
	}

	primaryIds := make(map[int64]int64, len(data.categories))

	for _, category := range data.categories {
		if category.ParentCategoryId == models.LevelOneTransactionCategoryParentId {
			primaryIds[category.CategoryId] = category.CategoryId
		} else {
			primaryIds[category.CategoryId] = category.ParentCategoryId
		}
	}

	sumByPrimaryCategory := func(items []*models.TransactionTotalAmount) map[int64]int64 {
		amounts := make(map[int64]int64)

		for _, item := range items {
			if item.Type != models.TRANSACTION_DB_TYPE_EXPENSE {
				continue
			}

			primaryId, categoryExists := primaryIds[item.CategoryId]
			currency, accountExists := currencies[item.AccountId]

			if !categoryExists || !accountExists {
				continue
			}

			amount := item.Amount

			if currency != data.currency {
				converted, ok := exchangeExpenseViewAmount(amount, data.rates[currency], data.rates[data.currency])

				if !ok {
					response.Incomplete = true
					continue
				}

				amount = converted
			}

			amounts[primaryId] += amount.Int64()
		}

		return amounts
	}

	current := sumByPrimaryCategory(data.current)

	for _, amount := range sumByPrimaryCategory(data.previous) {
		response.PreviousTotal += amount
	}

	effectiveBudgets := make(map[int64]int64)

	for _, budget := range data.budgets {
		if budget.StartYearMonth <= data.yearMonth {
			effectiveBudgets[budget.CategoryId] = budget.Amount
		}
	}

	for _, category := range data.categories {
		if category.ParentCategoryId != models.LevelOneTransactionCategoryParentId {
			continue
		}

		spent := current[category.CategoryId]
		budget := effectiveBudgets[category.CategoryId]

		if spent == 0 && budget <= 0 {
			continue
		}

		response.Total += spent

		if budget > 0 {
			response.BudgetTotal += budget
			response.BudgetedSpent += spent
		} else {
			response.UnbudgetedSpent += spent
		}

		response.Categories = append(response.Categories, &models.ExpenseViewCategory{
			Name:   category.Name,
			Spent:  spent,
			Budget: budget,
		})
	}

	// budgeted categories first, the most used budget on top, then unbudgeted ones by spending
	sort.SliceStable(response.Categories, func(i, j int) bool {
		a, b := response.Categories[i], response.Categories[j]

		if (a.Budget > 0) != (b.Budget > 0) {
			return a.Budget > 0
		}

		if a.Budget > 0 {
			return float64(a.Spent)/float64(a.Budget) > float64(b.Spent)/float64(b.Budget)
		}

		return a.Spent > b.Spent
	})

	return response
}

// setExpenseViewTexts fills the texts which widget apps show as they are
func setExpenseViewTexts(response *models.ExpenseViewResponse, previousMonth time.Month) {
	money := func(cents int64) string {
		// group the digits of the rounded absolute value, so the sign never gets a separator
		sign := ""
		absolute := cents

		if absolute < 0 {
			absolute = -absolute
		}

		units := (absolute + 50) / 100

		if cents < 0 && units > 0 {
			sign = "-"
		}

		text := strconv.FormatInt(units, 10)

		for i := len(text) - 3; i > 0; i -= 3 {
			text = text[:i] + "," + text[i:]
		}

		if response.Currency == "USD" {
			return sign + "$" + text
		}

		return response.Currency + " " + sign + text
	}

	response.TotalText = money(response.Total)
	response.PreviousText = previousMonth.String() + ": " + money(response.PreviousTotal)

	if response.BudgetTotal <= 0 {
		response.BudgetText = "No budgets"
	} else if response.BudgetedSpent > response.BudgetTotal {
		response.BudgetText = money(response.BudgetedSpent-response.BudgetTotal) + " over " + money(response.BudgetTotal) + " budgets"
	} else {
		response.BudgetText = money(response.BudgetTotal-response.BudgetedSpent) + " left of " + money(response.BudgetTotal) + " budgets"
	}

	// widgets show the texts as they are, so they have to carry the warning themselves
	if response.Incomplete {
		response.TotalText += " (incomplete)"
		response.PreviousText += " (incomplete)"
		response.BudgetText += " (incomplete)"
	}
}

// exchangeExpenseViewAmount converts an amount between two rates of the same base currency, truncating like the web app
func exchangeExpenseViewAmount(amount *big.Int, fromRateText string, toRateText string) (*big.Int, bool) {
	fromRate, fromOk := new(big.Rat).SetString(fromRateText)
	toRate, toOk := new(big.Rat).SetString(toRateText)

	if !fromOk || !toOk || fromRate.Sign() <= 0 || toRate.Sign() <= 0 {
		return nil, false
	}

	converted := new(big.Rat).Mul(new(big.Rat).SetInt(amount), toRate)
	converted.Quo(converted, fromRate)

	return new(big.Int).Quo(converted.Num(), converted.Denom()), true
}
