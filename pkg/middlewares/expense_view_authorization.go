package middlewares

import (
	"crypto/subtle"
	"strings"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// ExpenseViewKeyHeaderName is the header which carries the expense view key
const ExpenseViewKeyHeaderName = "X-View-Key"

// ExpenseViewKeyQueryName is the query parameter which carries the key for widget apps that cannot send headers
const ExpenseViewKeyQueryName = "key"

// ExpenseViewKeyAuthorization verifies the dedicated key of the read-only expense view.
func ExpenseViewKeyAuthorization(config *settings.Config) core.MiddlewareHandlerFunc {
	return func(c *core.WebContext) {
		expected := config.ExpenseViewAPIKey
		actual := strings.TrimSpace(c.GetHeader(ExpenseViewKeyHeaderName))

		if actual == "" {
			actual = strings.TrimSpace(c.Query(ExpenseViewKeyQueryName))
		}

		if expected == "" || subtle.ConstantTimeCompare([]byte(expected), []byte(actual)) != 1 {
			utils.PrintJsonErrorResult(c, errs.ErrUnauthorizedAccess)
			return
		}

		c.Next()
	}
}
