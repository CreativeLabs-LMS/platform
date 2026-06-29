package models

import "testing"

func TestEMSLevel(t *testing.T) {
	cases := []struct {
		ems  float64
		want MasteryLevel
	}{
		{0.0, MasteryWorkingTowards},
		{0.39, MasteryWorkingTowards},
		{0.4, MasteryDeveloping},
		{0.69, MasteryDeveloping},
		{0.7, MasterySecure},
		{0.89, MasterySecure},
		{0.9, MasteryMastered},
		{1.0, MasteryMastered},
	}
	for _, tc := range cases {
		if got := EMSLevel(tc.ems); got != tc.want {
			t.Errorf("EMSLevel(%v) = %q, want %q", tc.ems, got, tc.want)
		}
	}
}
