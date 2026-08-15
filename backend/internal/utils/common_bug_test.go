package utils

import (
	"testing"
	"time"
)

func TestPercentileInt_DoesNotMutateInput(t *testing.T) {
	in := []int{3, 1, 2}
	_ = PercentileInt(in, 50)
	if in[0] != 3 || in[1] != 1 || in[2] != 2 {
		t.Fatalf("input mutated to %v", in)
	}
}

func TestIsWorkday_ExcludesSaturday(t *testing.T) {
	sat := time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC) // Saturday
	if IsWorkday(sat) {
		t.Fatal("Saturday should not be a workday")
	}
}

func TestAverageInt_SimpleMean(t *testing.T) {
	got := AverageInt([]int{2, 4})
	if got != 3 {
		t.Fatalf("average=%d, want 3", got)
	}
}

func TestToJSON_UnsupportedTypeReturnsEmptyObject(t *testing.T) {
	got := ToJSON(make(chan int))
	if got != "{}" {
		t.Fatalf("unsupported type JSON=%q, want {}", got)
	}
}

func TestParseHM_AcceptsHHMM(t *testing.T) {
	h, m, err := ParseHM("09:30")
	if err != nil {
		t.Fatalf("09:30 should parse: %v", err)
	}
	if h != 9 || m != 30 {
		t.Fatalf("got %d:%d, want 9:30", h, m)
	}
}
