// rachio asks Rachio's cloud API about an account's irrigation controllers
// and drives them; the command is internal/cli.
package main

import (
	"context"
	"os"
	"time"

	"github.com/mycophonic/primordium/app"
	"github.com/mycophonic/primordium/app/shutdown"
	"go.farcloser.world/xhttp"

	"github.com/duncanite/go-rachio/internal/cli"
)

// requestTimeout bounds one request to Rachio's servers.
const requestTimeout = 30 * time.Second

func main() {
	app.Main(&app.Options{Name: "rachio"}, func(ctx context.Context) error {
		// The strictest Rachio's servers take: a key exchange on a curve
		// alone, and the keys a public authority issues.
		client := xhttp.NewClient(xhttp.Config{TLS: xhttp.Classical, Certificates: xhttp.AnyKeys})
		client.Timeout = requestTimeout

		if code := cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr, client, os.Getenv); code != cli.ExitOK {
			return shutdown.ExitError(code)
		}

		return nil
	})
}
