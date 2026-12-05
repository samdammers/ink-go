package ink

import "testing"

// The expected values are what java.util.Random produces for these seeds.
func TestJavaRandomMatchesJava(t *testing.T) {
	// new Random(42).nextInt(10), ten times
	r := newJavaRandom(42)
	for i, want := range []int32{0, 3, 8, 4, 0, 5, 5, 8, 9, 3} {
		if got := r.nextInt(10); got != want {
			t.Errorf("seed 42, nextInt(10) #%d = %d, want %d", i, got, want)
		}
	}

	// new Random(0).nextInt(16): a power of two takes the other branch
	if got := newJavaRandom(0).nextInt(16); got != 11 {
		t.Errorf("seed 0, nextInt(16) = %d, want 11", got)
	}

	// new Random(0).nextInt(Integer.MAX_VALUE)
	if got := newJavaRandom(0).nextPositiveInt(); got != 1569741360 {
		t.Errorf("seed 0, nextInt(MAX_VALUE) = %d, want 1569741360", got)
	}
}
