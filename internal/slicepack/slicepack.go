package slicepack
type Batch struct { buf []byte; recs [][]byte }
func (b *Batch) Append(data []byte) {
	copy := append([]byte(nil), data...)
	b.recs = append(b.recs, copy)
}
func (b Batch) Get(i int) []byte { return b.recs[i] }
