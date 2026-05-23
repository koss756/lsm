package memtable

type InternalKey struct {
	Key   []byte
	Value []byte
	Seq   uint64
	Kind  Kind
}

type Kind uint8

const (
	KindDelete Kind = 0
	KindPut    Kind = 1
)
