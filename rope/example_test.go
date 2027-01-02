package rope_test

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/lock14/collections/rope"
)

func ExampleRope() {
	// Edit a multi-line Go snippet without copying the entire document.
	doc := rope.New("func main() {\n\tprintln(\"hi\")\n}\n")
	off := doc.LineColToOffset(1, 9)
	doc.Replace(off, off+4, "\"hello\"")
	doc.Insert(doc.LineStart(1), "\t// greeting\n")
	doc.Delete(doc.Len()-1, doc.Len()) // trim trailing newline

	fmt.Printf("len=%d lines=%d byte[0]=%c\n",
		doc.Len(), doc.LineCount(), doc.ByteAt(0))
	fmt.Printf("slice(0,11): %q\n", doc.Slice(0, 11))
	fmt.Println(doc.String())

	doc.Clear()
	fmt.Printf("after clear: len=%d lines=%d\n", doc.Len(), doc.LineCount())
	// Output:
	// len=46 lines=4 byte[0]=f
	// slice(0,11): "func main()"
	// func main() {
	// 	// greeting
	// 	println("hello")
	// }
	// after clear: len=0 lines=1
}

func ExampleRope_LineColToOffset() {
	// Convert between byte offsets and zero-based (line, col) coordinates.
	src := rope.New("alpha\nbeta\ngamma")
	off := src.LineColToOffset(1, 2)
	line, col := src.OffsetToLineCol(off)

	fmt.Printf("line 1 starts at %d: %q\n", src.LineStart(1), src.Line(1))
	fmt.Printf("round-trip offset=%d -> (%d,%d)\n", off, line, col)
	fmt.Printf("lines: %v\n", slices.Collect(src.Lines()))
	fmt.Printf("chunk count: %d\n", len(slices.Collect(src.Chunks())))
	// Output:
	// line 1 starts at 6: "beta"
	// round-trip offset=8 -> (1,2)
	// lines: [alpha beta gamma]
	// chunk count: 1
}

func ExampleRope_WriteTo() {
	// Build a rope via io.Writer, io.StringWriter, and io.ByteWriter, then
	// stream it with io.WriterTo and random-read a slice via io.ReaderAt.
	var r rope.Rope
	nw, err := r.Write([]byte("header\n"))
	fmt.Printf("Write: n=%d err=%v\n", nw, err)

	ns, err := r.WriteString("body")
	fmt.Printf("WriteString: n=%d err=%v\n", ns, err)

	if err := r.WriteByte('!'); err != nil {
		fmt.Printf("WriteByte err: %v\n", err)
	}

	var out strings.Builder
	total, err := r.WriteTo(&out)
	fmt.Printf("WriteTo: n=%d err=%v\n", total, err)

	buf := make([]byte, 5)
	nr, err := r.ReadAt(buf, 7)
	fmt.Printf("ReadAt(7): n=%d err=%v data=%q\n", nr, err, string(buf[:nr]))
	if _, eofErr := r.ReadAt(buf, int64(r.Len())); eofErr == io.EOF {
		fmt.Println("ReadAt(end): EOF")
	}
	// Output:
	// Write: n=7 err=<nil>
	// WriteString: n=4 err=<nil>
	// WriteTo: n=12 err=<nil>
	// ReadAt(7): n=5 err=<nil> data="body!"
	// ReadAt(end): EOF
}

func ExampleRope_Clone() {
	// Snapshot a buffer to preview an edit without mutating the original.
	base := rope.New("timeout=5s\nretries=3")
	preview := base.Clone()
	preview.Replace(8, 10, "30s")

	fmt.Printf("base line 0: %s\n", base.Line(0))
	fmt.Printf("preview line 0: %s\n", preview.Line(0))
	// Output:
	// base line 0: timeout=5s
	// preview line 0: timeout=30s
}
