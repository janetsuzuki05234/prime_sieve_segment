// Package prime_sieve_segment provides a segmented sieve of Eratosthenes
// that enumerates prime numbers within a bounded uint64 range.
//
// The implementation is deliberately split into two phases: a small base
// sieve over the integers up to sqrt(high), and a set of segment sweeps that
// mark composites in [low, high]. This keeps memory proportional to the
// segment size rather than to high, which matters when high is large.
package prime_sieve_segment

import (
	"math/bits"
)

// PrimesInRange returns all primes p with low <= p <= high, in ascending order.
//
// The result is a freshly allocated []uint64. If low > high the result is nil.
// Low is clamped to 2, because no prime is smaller than 2.
//
// The caller chooses segmentSize; it is the number of integers examined per
// sweep. SegmentSize is clamped to a minimum of 1 and a maximum of 1<<20 to
// bound the allocation done by the caller's argument. A segmentSize of 0 or
// a value above the maximum is replaced by the default of 1<<16.
func PrimesInRange(low, high uint64, segmentSize uint64) []uint64 {
	if low > high {
		return nil
	}
	if low < 2 {
		low = 2
	}
	if high < 2 {
		return nil
	}

	segmentSize = normalizeSegmentSize(segmentSize)

	limit := isqrt(high)
	base := simpleSieve(limit)
	if len(base) == 0 {
		// high < 4, so every candidate in [low, high] is 2 or 3.
		return smallRange(low, high)
	}

	var out []uint64
	for start := low; start <= high; {
		end := start + segmentSize - 1
		if end < start || end > high {
			// end < start only on uint64 overflow; clamp to high.
			end = high
		}
		out = append(out, sieveSegment(start, end, base)...)
		if end == high {
			break
		}
		start = end + 1
	}
	return out
}

// normalizeSegmentSize keeps the segment size inside a range that keeps the
// per-sweep allocation predictable. Zero means "use the default".
func normalizeSegmentSize(segmentSize uint64) uint64 {
	const (
		defaultSegmentSize = 1 << 16
		maxSegmentSize     = 1 << 20
	)
	if segmentSize == 0 {
		return defaultSegmentSize
	}
	if segmentSize > maxSegmentSize {
		return maxSegmentSize
	}
	return segmentSize
}

// simpleSieve returns every prime <= limit using a plain bit slice.
// limit is small (sqrt of the caller's high), so a full sieve is cheap.
func simpleSieve(limit uint64) []uint64 {
	if limit < 2 {
		return nil
	}
	// limit+1 slots; index 0 and 1 are never prime.
	size := int(limit) + 1
	composite := make([]bool, size)
	for i := 2; i <= int(limit); i++ {
		if composite[i] {
			continue
		}
		for j := i * i; j <= int(limit); j += i {
			composite[j] = true
		}
	}
	primes := make([]uint64, 0, size/4)
	for i := 2; i <= int(limit); i++ {
		if !composite[i] {
			primes = append(primes, uint64(i))
		}
	}
	return primes
}

// smallRange handles the case where the base sieve is empty (high < 4).
func smallRange(low, high uint64) []uint64 {
	var out []uint64
	for n := low; n <= high; n++ {
		if n == 2 || n == 3 {
			out = append(out, n)
		}
		if n == high {
			break
		}
	}
	return out
}

// sieveSegment marks composites in [start, end] using the base primes and
// returns the survivors. start is guaranteed to be >= 2 by the caller.
func sieveSegment(start, end uint64, base []uint64) []uint64 {
	span := end - start + 1
	// span fits in an int because segmentSize is capped at 1<<20.
	composite := make([]bool, int(span))
	for _, p := range base {
		if p*p > end {
			break
		}
		// First multiple of p that is >= start.
		var first uint64
		if start%p == 0 {
			first = start
		} else {
			first = start + p - start%p
		}
		if first < p*p {
			first = p * p
		}
		for m := first; m <= end; m += p {
			composite[m-start] = true
		}
	}
	out := make([]uint64, 0, int(span)/8+1)
	for i := uint64(0); i < span; i++ {
		if !composite[i] {
			out = append(out, start+i)
		}
	}
	return out
}

// isqrt returns floor(sqrt(n)) using integer arithmetic only, so the result
// is exact and no floating-point rounding can creep into the sieve bound.
func isqrt(n uint64) uint64 {
	if n == 0 {
		return 0
	}
	// Start from a power-of-two upper bound and converge downward.
	x := uint64(1) << ((bits.Len64(n) + 1) / 2)
	for {
		y := (x + n/x) / 2
		if y >= x {
			break
		}
		x = y
	}
	return x
}
