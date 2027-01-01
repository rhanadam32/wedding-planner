package handlers

import (
	"testing"
)

func TestFetchTargetTabungan_ZeroUser(t *testing.T) {
	goal, err := FetchTargetTabungan(0)
	if err != nil {
		t.Fatalf("expected nil error for id_user 0, got %v", err)
	}
	if goal.IDUser != 0 || goal.TargetTabungan != 0 {
		t.Errorf("expected zero goal, got %+v", goal)
	}
}

func TestSaveTargetTabungan_Validation(t *testing.T) {
	if _, err := SaveTargetTabungan(0, 10000000); err == nil {
		t.Errorf("expected error when id_user <= 0")
	}
	if _, err := SaveTargetTabungan(1, -500); err == nil {
		t.Errorf("expected error when target_tabungan < 0")
	}
}
