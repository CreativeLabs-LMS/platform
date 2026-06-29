package adaptive

import "testing"

func TestUpdateEMS_CorrectWithSpeedBonus(t *testing.T) {
	newEMS, delta := UpdateEMS(0.5, true, 3.0, 5, 0, 1.0)
	if delta <= 0 {
		t.Fatalf("expected positive delta, got %v", delta)
	}
	if newEMS <= 0.5 {
		t.Fatalf("expected EMS increase, got %v", newEMS)
	}
	if newEMS > 1.0 {
		t.Fatalf("EMS must not exceed 1.0, got %v", newEMS)
	}
}

func TestUpdateEMS_PartialCredit(t *testing.T) {
	_, deltaFull := UpdateEMS(0.5, true, 10.0, 3, 0, 1.0)
	_, deltaPartial := UpdateEMS(0.5, true, 10.0, 3, 0, 0.5)
	if deltaPartial >= deltaFull {
		t.Fatalf("partial credit delta %v should be less than full %v", deltaPartial, deltaFull)
	}
}

func TestUpdateEMS_IncorrectWithHints(t *testing.T) {
	newEMS, delta := UpdateEMS(0.5, false, 10.0, 3, 2, 0.0)
	if delta >= 0 {
		t.Fatalf("expected negative delta, got %v", delta)
	}
	if newEMS >= 0.5 {
		t.Fatalf("expected EMS decrease, got %v", newEMS)
	}
	if newEMS < 0 {
		t.Fatalf("EMS must not go below 0, got %v", newEMS)
	}
}

func TestUpdateEMS_ClampAtOne(t *testing.T) {
	newEMS, _ := UpdateEMS(0.99, true, 2.0, 5, 0, 1.0)
	if newEMS != 1.0 {
		t.Fatalf("expected clamp at 1.0, got %v", newEMS)
	}
}

func TestReviewIntervalHours(t *testing.T) {
	cases := []struct {
		ems  float64
		want int
	}{
		{0.0, 4},
		{0.29, 4},
		{0.3, 24},
		{0.59, 24},
		{0.6, 72},
		{0.79, 72},
		{0.8, 168},
		{0.94, 168},
		{0.95, 720},
		{1.0, 720},
	}
	for _, tc := range cases {
		if got := ReviewIntervalHours(tc.ems); got != tc.want {
			t.Errorf("ReviewIntervalHours(%v) = %d, want %d", tc.ems, got, tc.want)
		}
	}
}
