package ink

// javaRandom produces the same numbers as java.util.Random does for the same
// seed. Ink's RANDOM, shuffles and LIST_RANDOM are defined in terms of the
// reference runtime's generator, so a story that sets a seed with SEED_RANDOM
// plays out the same way here as it does there. It is not for anything that
// needs unpredictable numbers.
type javaRandom struct {
	seed int64
}

const (
	javaRandomMultiplier = 0x5DEECE66D
	javaRandomAddend     = 0xB
	javaRandomMask       = (1 << 48) - 1
	javaMaxInt           = 1<<31 - 1
)

// newJavaRandom creates a generator from a seed, like new Random(seed).
func newJavaRandom(seed int) *javaRandom {
	return &javaRandom{seed: (int64(int32(seed)) ^ javaRandomMultiplier) & javaRandomMask} //nolint:gosec // ink seeds are 32-bit, as in the reference runtime
}

// next returns the next pseudorandom number with the given number of bits.
func (r *javaRandom) next(bits uint) int32 {
	r.seed = (r.seed*javaRandomMultiplier + javaRandomAddend) & javaRandomMask
	return int32(r.seed >> (48 - bits)) //nolint:gosec // truncation is how the algorithm is defined
}

// nextInt returns a number from 0 up to, but not including, bound, like
// Random.nextInt(bound). The bound must be positive.
func (r *javaRandom) nextInt(bound int32) int32 {
	value := r.next(31)
	limit := bound - 1

	// A bound that is a power of two takes the high bits directly
	if bound&limit == 0 {
		return int32((int64(bound) * int64(value)) >> 31) //nolint:gosec // result is below bound
	}

	// Otherwise reject the values that would make the result uneven. The
	// overflow of the 32-bit sum is what detects them.
	candidate := value
	value = candidate % bound
	for candidate-value+limit < 0 {
		candidate = r.next(31)
		value = candidate % bound
	}
	return value
}

// nextPositiveInt returns a number from 0 up to, but not including, the
// largest 32-bit integer. It is what ink uses before taking a remainder.
func (r *javaRandom) nextPositiveInt() int {
	return int(r.nextInt(javaMaxInt))
}
