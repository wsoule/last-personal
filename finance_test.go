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
		{loanComparisonHandler, "loanAmount=20000&interestRate=6&termMonths=60&investmentReturnRate=7", "investing wins"},
		{loanComparisonHandler, "loanAmount=20000&interestRate=9&termMonths=60&investmentReturnRate=0", "loan payoff wins"},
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
