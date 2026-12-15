package diff_test

import (
	"fmt"

	diff "github.com/bowerbird-si/laravel-go-diff"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	builder, err := diff.NewStrictUnifiedDiffOutputBuilder(
		diff.WithFromFile("Original"),
		diff.WithToFile("New"),
	)
	if err != nil {
		panic(err)
	}

	differ := diff.NewDiffer(builder)
	fmt.Print(differ.Diff("foo\nbar\n", "foo\nbaz\n"))
	// Output:
	// --- Original
	// +++ New
	// @@ -1,2 +1,2 @@
	//  foo
	// -bar
	// +baz
}

func ExampleDiffOnlyOutputBuilder() {
	differ := diff.NewDiffer(diff.NewDiffOnlyOutputBuilder(
		diff.WithDiffOnlyHeader(""),
	))
	fmt.Print(differ.Diff("keep\nold\n", "keep\nnew\n"))
	// Output:
	// -old
	// +new
}

func ExampleParser_Parse() {
	patch := "--- a/config.toml\n+++ b/config.toml\n@@ -1,2 +1,2 @@\n mode = \"dev\"\n-debug = true\n+debug = false\n"
	diffs := diff.NewParser().Parse(patch)

	fmt.Printf("%s -> %s (%d chunk)\n", diffs[0].From(), diffs[0].To(), len(diffs[0].Chunks()))
	for _, line := range diffs[0].Chunks()[0].Lines() {
		if line.IsAdded() {
			fmt.Println("added:", line.Content())
		}
	}
	// Output:
	// a/config.toml -> b/config.toml (1 chunk)
	// added: debug = false
}
