// Command katamaran runs the Katamaran manager, an Open Application Model
// runtime for Kubernetes.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run starts the manager and blocks until ctx is done. With --version, it
// prints the version and returns.
func run(ctx context.Context, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("katamaran", flag.ContinueOnError)
	flags.SetOutput(out)
	showVersion := flags.Bool("version", false, "print the version and exit")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	v := currentVersion()
	if *showVersion {
		_, err := fmt.Fprintln(out, v)
		return err
	}

	if _, err := fmt.Fprintf(out, "Started Katamaran %s\n", v); err != nil {
		return err
	}
	<-ctx.Done()
	_, err := fmt.Fprintln(out, "Stopped Katamaran")
	return err
}
