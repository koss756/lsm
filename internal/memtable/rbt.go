package memtable

type Node struct {
	Entry  InternalKey
	Left   *Node
	Right  *Node
	Parent *Node
	Color  Color
}

type Color struct {
}
