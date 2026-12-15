package laraveldiff_test

import (
	"context"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"github.com/bowerbird-si/laravel-go-diff/laraveldiff"
)

func Example() {
	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(nil),
		Packages: []laravel.Package{
			laraveldiff.New(func(cfg *laraveldiff.Config) {
				cfg.FromFile = "before.txt"
				cfg.ToFile = "after.txt"
			}),
		},
	})
	if err != nil {
		panic(err)
	}
	defer func() { _ = app.Close() }()

	ctx := app.Context(context.Background())
	patch, err := laraveldiff.Diff(ctx, "alpha\nbeta\n", "alpha\ngamma\n")
	if err != nil {
		panic(err)
	}
	fmt.Print(patch)
	// Output:
	// --- before.txt
	// +++ after.txt
	// @@ -1,2 +1,2 @@
	//  alpha
	// -beta
	// +gamma
}
