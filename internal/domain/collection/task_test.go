package collection

import "testing"

func TestNormalizeLegacyMonthlySalary(t *testing.T) {
	plan := SearchPlan{JobType: "internship", MinSalaryK: 5}
	plan.Normalize()
	if plan.PayUnit != "month_k" || plan.MinPay != 5 {
		t.Fatalf("legacy salary changed meaning: %#v", plan)
	}
}
