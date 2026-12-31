package rope_test

import (
	"fmt"
	"slices"
	"strings"

	"github.com/lock14/collections/rope"
)

func ExampleNew() {
	// Apply non-contiguous edits in reverse offset order without copying the
	// whole buffer.
	r := rope.New("func main() {\n\tprintln(\"hi\")\n}\n")
	off := r.LineColToOffset(1, 9)
	r.Replace(off, off+4, "\"hello world\"")
	fmt.Println(r.Line(1))
	// Output:
	// 	println("hello world")
}

func ExampleRope_Len() {
	r := rope.New("hello")
	fmt.Println(r.Len())
	// Output:
	// 5
}

func ExampleRope_LineCount() {
	r := rope.New("a\nb\nc")
	fmt.Println(r.LineCount())
	// Output:
	// 3
}

func ExampleRope_ByteAt() {
	r := rope.New("hello")
	fmt.Printf("%c\n", r.ByteAt(1))
	// Output:
	// e
}

func ExampleRope_Slice() {
	r := rope.New("hello world")
	fmt.Println(r.Slice(6, 11))
	// Output:
	// world
}

func ExampleRope_Insert() {
	r := rope.New("hlo")
	r.Insert(1, "el")
	fmt.Println(r)
	// Output:
	// hello
}

func ExampleRope_Delete() {
	r := rope.New("hexxllo")
	r.Delete(2, 4)
	fmt.Println(r)
	// Output:
	// hello
}

func ExampleRope_Replace() {
	r := rope.New("hello world")
	r.Replace(6, 11, "go")
	fmt.Println(r)
	// Output:
	// hello go
}

func ExampleRope_Clear() {
	r := rope.New("text")
	r.Clear()
	fmt.Println(r.Len(), r.LineCount())
	// Output:
	// 0 1
}

func ExampleRope_Clone() {
	a := rope.New("alpha")
	b := a.Clone()
	b.Insert(5, " beta")
	fmt.Println(a, "|", b)
	// Output:
	// alpha | alpha beta
}

func ExampleRope_Line() {
	r := rope.New("first\nsecond\nthird")
	fmt.Println(r.Line(1))
	// Output:
	// second
}

func ExampleRope_LineStart() {
	r := rope.New("first\nsecond\nthird")
	fmt.Println(r.LineStart(1))
	// Output:
	// 6
}

func ExampleRope_OffsetToLineCol() {
	r := rope.New("first\nsecond")
	fmt.Println(r.OffsetToLineCol(8))
	// Output:
	// 1 2
}

func ExampleRope_LineColToOffset() {
	r := rope.New("first\nsecond")
	fmt.Println(r.LineColToOffset(1, 2))
	// Output:
	// 8
}

func ExampleRope_Chunks() {
	r := rope.New("hello")
	fmt.Println(len(slices.Collect(r.Chunks())))
	// Output:
	// 1
}

func ExampleRope_Lines() {
	r := rope.New("a\nb\nc")
	fmt.Println(slices.Collect(r.Lines()))
	// Output:
	// [a b c]
}

func ExampleRope_String() {
	r := rope.New("hello")
	fmt.Println(r.String())
	// Output:
	// hello
}

func ExampleRope_WriteTo() {
	var sb strings.Builder
	r := rope.New("hello\nworld")
	n, err := r.WriteTo(&sb)
	fmt.Println(n, err, sb.String())
	// Output:
	// 11 <nil> hello
	// world
}
