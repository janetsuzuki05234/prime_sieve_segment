# prime_sieve_segment

Enumerates every prime in a bounded `uint64` range using a segmented sieve of Eratosthenes, so peak memory tracks the segment size rather than the upper bound.

```go
package main

import (
	"fmt"

	"prime_sieve_segment"
)

func main() {
	primes := prime_sieve_segment.PrimesInRange(1_000_000, 1_001_000, 0)
	for _, p := range primes {
		fmt.Println(p)
	}
}
```

## Why this exists

A plain sieve of Eratosthenes needs a bit per integer up to `high`. For a range near 10^12 that is 125 GB of marking, which is not viable. Segmenting lets you sieve `[low, high]` while only holding one window of composites at a time; the base primes up to `sqrt(high)` are computed once and reused for every window. The trade-off is that `PrimesInRange` returns a fully materialised `[]uint64`, so the result itself still scales with the number of primes found. If you need to stream instead, call the exported function per segment and consume each slice before asking for the next one.

## API

- `PrimesInRange(low, high uint64, segmentSize uint64) []uint64` returns all primes `p` with `low <= p <= high` in ascending order. It returns `nil` when `low > high` or `high < 2`. `low` is clamped to 2. `segmentSize` is the number of integers examined per sweep; `0` selects the default of 65536, and any value above 1048576 is clamped to that maximum so a single segment cannot allocate an unbounded slice.

## What to watch for

The awkward case is `segmentSize = 1`. Each call still returns a correct slice, but the sieve degenerates into one-element sweeps and the per-segment overhead dominates. Use the default unless you have measured a reason not to. The other edge is `low` sitting inside a prime's composite run: the segment does not assume `low` is aligned to any base prime, so it computes the first multiple of each base prime at or above `low` rather than starting from `p*p` unconditionally.
