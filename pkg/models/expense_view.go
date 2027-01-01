package models

// ExpenseViewResponse represents the read-only summary of the current month expenses.
// All amounts are in cents of Currency.
type ExpenseViewResponse struct {
	Month           string                 `json:"month"`
	Currency        string                 `json:"currency"`
	Total           int64                  `json:"total"`
	PreviousMonth   string                 `json:"previousMonth"`
	PreviousTotal   int64                  `json:"previousTotal"`
	BudgetTotal     int64                  `json:"budgetTotal"`
	BudgetedSpent   int64                  `json:"budgetedSpent"`
	UnbudgetedSpent int64                  `json:"unbudgetedSpent"`
	Incomplete      bool                   `json:"incomplete"`
	Categories      []*ExpenseViewCategory `json:"categories"`

	// preformatted texts for widget apps, which cannot easily format amounts
	TotalText    string `json:"totalText"`
	PreviousText string `json:"previousText"`
	BudgetText   string `json:"budgetText"`
}

// ExpenseViewCategory represents the current month expenses of a primary category, Budget is 0 when it has none
type ExpenseViewCategory struct {
	Name   string `json:"name"`
	Spent  int64  `json:"spent"`
	Budget int64  `json:"budget"`
}
