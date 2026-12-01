package prime_sieve_segment

import (
	"reflect"
	"testing"
)

func TestPrimesInRangeSmall(t *testing.T) {
	got := PrimesInRange(0, 30, 0)
	want := []uint64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("PrimesInRange(0,30,0) = %v, want %v", got, want)
	}
}

func TestPrimesInRangeBelowTwo(t *testing.T) {
	got := PrimesInRange(0, 1, 4)
	if got != nil {
		t.Fatalf("PrimesInRange(0,1,4) = %v, want nil", got)
	}
}

func TestPrimesInRangeLowGreaterThanHigh(t *testing.T) {
	got := PrimesInRange(50, 10, 8)
	if got != nil {
		t.Fatalf("PrimesInRange(50,10,8) = %v, want nil", got)
	}
}

func TestPrimesInRangeSinglePrime(t *testing.T) {
	got := PrimesInRange(7, 7, 1)
	want := []uint64{7}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("PrimesInRange(7,7,1) = %v, want %v", got, want)
	}
}

func TestPrimesInRangeSingleComposite(t *testing.T) {
	got := PrimesInRange(8, 8, 1)
	if got != nil {
		t.Fatalf("PrimesInRange(8,8,1) = %v, want nil", got)
	}
}

func TestPrimesInRangeSegmentBoundary(t *testing.T) {
	// Force several segments with a tiny segment size and check that the
	// boundary handling does not drop or duplicate entries.
	got := PrimesInRange(10, 60, 3)
	want := []uint64{11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("PrimesInRange(10,60,3) = %v, want %v", got, want)
	}
}

func TestPrimesInRangeHighEqualsTwo(t *testing.T) {
	got := PrimesInRange(2, 2, 0)
	want := []uint64{2}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("PrimesInRange(2,2,0) = %v, want %v", got, want)
	}
}

func TestPrimesInRangeHighEqualsThree(t *testing.T) {
	got := PrimesInRange(2, 3, 0)
	want := []uint64{2, 3}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("PrimesInRange(2,3,0) = %v, want %v", got, want)
	}
}

func TestPrimesInRangeEmptyInsideRange(t *testing.T) {
	got := PrimesInRange(24, 28, 2)
	if got != nil {
		t.Fatalf("PrimesInRange(24,28,2) = %v, want nil", got)
	}
}

func TestPrimesInRangeLargeSegmentSizeClamped(t *testing.T) {
	// A segment size above the internal cap must still produce correct output.
	got := PrimesInRange(1, 20, 1<<30)
	want := []uint64{2, 3, 5, 7, 11, 13, 17, 19}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("PrimesInRange(1,20,1<<30) = %v, want %v", got, want)
	}
}

func TestPrimesInRangeSegmentSizeOne(t *testing.T) {
	got := PrimesInRange(2, 10, 1)
	want := []uint64{2, 3, 5, 7}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("PrimesInRange(2,10,1) = %v, want %v", got, want)
	}
}

func TestPrimesInRangeCountUnder100(t *testing.T) {
	got := PrimesInRange(0, 99, 7)
	if len(got) != 25 {
		t.Fatalf("len(PrimesInRange(0,99,7)) = %d, want 25", len(got))
	}
	if got[0] != 2 || got[len(got)-1] != 97 {
		t.Fatalf("endpoints = %d..%d, want 2..97", got[0], got[len(got)-1])
	}
}

func TestPrimesInRangeLowInsideComposite(t *testing.T) {
	// low starts in the middle of a composite run; the segment must not
	// assume low is aligned to any prime.
	got := PrimesInRange(90, 100, 4)
	want := []uint64{97}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("PrimesInRange(90,100,4) = %v, want %v", got, want)
	}
}

func TestIsqrt(t *testing.T) {
	cases := []struct {
		n, want uint64
	}{
		{0, 0},
		{1, 1},
		{2, 1},
		{3, 1},
		{4, 2},
		{8, 2},
		{9, 3},
		{15, 3},
		{16, 4},
		{17, 4},
		{1 << 20, 1 << 10},
		{1<<20 + 1, 1 << 10},
	}
	for _, c := range cases {
		if got := isqrt(c.n); got != c.want {
			t.Errorf("isqrt(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}

func TestSimpleSieve(t *testing.T) {
	got := simpleSieve(30)
	want := []uint64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("simpleSieve(30) = %v, want %v", got, want)
	}
	if got := simpleSieve(1); got != nil {
		t.Fatalf("simpleSieve(1) = %v, want nil", got)
	}
}
