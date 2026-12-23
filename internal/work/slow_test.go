package work

import "testing"

var result int

func TestFib(t *testing.T) {
	for _, c := range []struct{ n, want int }{{0, 0}, {1, 1}, {2, 1}, {5, 5}, {10, 55}, {30, 832040}} {
		if Fib(c.n) != c.want || FibFast(c.n) != c.want {
			t.Fatalf("Fib(%d) != %d", c.n, c.want)
		}
	}
}
func BenchmarkFib(b *testing.B) {
	for i := 0; i < b.N; i++ {
		result = Fib(30)
	}
}
func BenchmarkFibFast(b *testing.B) {
	for i := 0; i < b.N; i++ {
		result = FibFast(30)
	}
}
