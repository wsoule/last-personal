package main

import (
	"html/template"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCalculateContributionGrowthZeroReturn(t *testing.T) {
	result := calculateContributionGrowth(ContributionGrowthRequest{
		ContributionAmount: 100,
		StartingAmount:     500,
		AnnualReturn:       0,
		Frequency:          "monthly",
		StartDate:          time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
		MaxPeriods:         12,
	})

	if !almostEqual(result.TotalContributions, 1200) {
		t.Fatalf("TotalContributions = %.2f, want 1200.00", result.TotalContributions)
	}
	if !almostEqual(result.ProjectedValue, 1700) {
		t.Fatalf("ProjectedValue = %.2f, want 1700.00", result.ProjectedValue)
	}
	if !almostEqual(result.InterestEarned, 0) {
		t.Fatalf("InterestEarned = %.2f, want 0.00", result.InterestEarned)
	}
	if len(result.Rows) != 13 {
		t.Fatalf("len(Rows) = %d, want 13", len(result.Rows))
	}
}

func TestCalculateContributionGrowthTargetHighlight(t *testing.T) {
	result := calculateContributionGrowth(ContributionGrowthRequest{
		ContributionAmount: 100,
		StartingAmount:     500,
		AnnualReturn:       0,
		TargetAmount:       1000,
		Frequency:          "monthly",
		StartDate:          time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
		MaxPeriods:         12,
	})

	if !result.TargetReached {
		t.Fatal("TargetReached = false, want true")
	}
	if result.TargetDate != "Jun 01, 2026" {
		t.Fatalf("TargetDate = %q, want Jun 01, 2026", result.TargetDate)
	}
	if len(result.Rows) != 6 {
		t.Fatalf("len(Rows) = %d, want 6", len(result.Rows))
	}
	if !result.Rows[len(result.Rows)-1].TargetReached {
		t.Fatal("final row should be highlighted as target reached")
	}
}

func TestTemplatesParse(t *testing.T) {
	funcMap := template.FuncMap{
		"currentYear": func() int { return 2026 },
		"asset":       assetURL,
		"tagSlug":     tagSlug,
	}

	parsedTemplates := template.Must(template.New("").Funcs(funcMap).ParseGlob("templates/*.html"))
	template.Must(parsedTemplates.ParseGlob("templates/partials/*.html"))
	template.Must(parsedTemplates.ParseGlob("templates/finance/*.html"))
}

func almostEqual(got, want float64) bool {
	return math.Abs(got-want) < 0.0001
}

func TestCalculatorsAnswerWithoutErrors(t *testing.T) {
	parseSiteTemplates(t)
	for _, c := range []struct {
		handler      http.HandlerFunc
		sent, answer string
	}{
		{returnCalcHandler, "initialInvestment=1000&finalValue=2000&years=5", "Percent Return"},
		{loanComparisonHandler, "loanAmount=20000&interestRate=6&termMonths=60&extraPayment=100&investmentReturnRate=7", "Investing wins by"},
		{loanComparisonHandler, "loanAmount=20000&interestRate=9&termMonths=60&extraPayment=100&investmentReturnRate=0", "Paying extra wins by"},
		{savingsGoalHandler, "goalAmount=100000&currentAge=30&targetAge=50&currentSavings=1000&annualReturn=7", "Interest Earned"},
		{contributionGrowthHandler, "contributionAmount=100&targetAmount=5000&startingAmount=0&annualReturn=7&frequency=monthly", "Target reached"},
		{fireCalcHandler, "currentAge=30&annualIncome=100000&annualExpenses=40000&currentSavings=10000&annualReturn=7&withdrawalRate=4", "Portfolio at FIRE"},
		{inflationCalcHandler, "amount=100&years=10&inflationRate=3", "Power Lost"},
		{debtCalcHandler, "debtAmount=10000&interestRate=18&minimumPayment=200&extraPayment=100", "Interest Saved"},
		{debtCalcHandler, "debtAmount=10000&interestRate=18&minimumPayment=200&extraPayment=0", "Total Paid"},
	} {
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(c.sent))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("HX-Request", "true")
		w := httptest.NewRecorder()
		c.handler(w, r)
		if page := w.Body.String(); strings.Contains(page, "error") || !strings.Contains(page, c.answer) {
			t.Errorf("%s: missing %q in %q", c.sent, c.answer, page)
		}
	}
}

// Both plans put the loan payment plus $100 a month toward a $20,000 loan over 60
// months. The amounts were worked out separately from the code.
func TestLoanComparisonSpendsTheSameCashBothWays(t *testing.T) {
	for _, c := range []struct {
		name             string
		loan, invest     float64
		winner           string
		payExtra, invval float64
	}{
		{"investing earns more", 6, 9, "Investing", 7091.36, 7542.41},
		{"the loan costs more", 9, 5, "Paying extra", 7380.03, 6800.61},
		{"near break-even", 6, 6.05, "Investing", 6978.89, 6985.98},
		{"same rate", 6, 6, "", 6977.00, 6977.00},
	} {
		got := calculateLoanComparison(LoanComparisonRequest{
			LoanAmount: 20000, InterestRate: c.loan, TermMonths: 60,
			InvestmentReturnRate: c.invest, ExtraPayment: 100,
		})
		if got.Winner != c.winner {
			t.Errorf("%s: winner = %q, want %q", c.name, got.Winner, c.winner)
		}
		if math.Abs(got.PayExtraValue-c.payExtra) > 0.01 || math.Abs(got.InvestValue-c.invval) > 0.01 {
			t.Errorf("%s: ended with %.2f and %.2f, want %.2f and %.2f",
				c.name, got.PayExtraValue, got.InvestValue, c.payExtra, c.invval)
		}
	}
}

func TestLoanComparisonEdges(t *testing.T) {
	// No interest either way: both plans are left with the same extra cash.
	even := calculateLoanComparison(LoanComparisonRequest{LoanAmount: 1200, TermMonths: 12, ExtraPayment: 100})
	if even.Winner != "" || even.PayoffMonths != 6 || !almostEqual(even.InvestValue, 1200) {
		t.Errorf("free loan: %q after %d months with %.2f", even.Winner, even.PayoffMonths, even.InvestValue)
	}
	// Enough extra to clear the loan at once still counts the leftover cash.
	big := calculateLoanComparison(LoanComparisonRequest{LoanAmount: 1000, InterestRate: 12, TermMonths: 12, ExtraPayment: 5000, InvestmentReturnRate: 5})
	if big.PayoffMonths != 1 || big.Winner != "Paying extra" {
		t.Errorf("big extra: %q after %d months", big.Winner, big.PayoffMonths)
	}
	if last := big.Schedule[len(big.Schedule)-1]; last.Invest.Balance != 0 || last.PayExtra.Balance != 0 {
		t.Errorf("the loan is still owed at the end: %+v", last)
	}
}
