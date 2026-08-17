package slicepack
type Batch struct { buf []byte; recs [][]byte }
func (b *Batch) Append(data []byte) {
	b.recs = append(b.recs, data)
}
func (b Batch) Get(i int) []byte { return b.recs[i] }
