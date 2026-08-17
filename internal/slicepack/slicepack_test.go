package slicepack_test
import ("testing"; "github.com/LYH2263/go-slicepack/internal/slicepack")
func TestAppendIndependent(t *testing.T) {
	var b slicepack.Batch
	shared := []byte("hello")
	b.Append(shared)
	shared[0] = 'H'
	if string(b.Get(0)) != "hello" { t.Fatalf("alias") }
}
