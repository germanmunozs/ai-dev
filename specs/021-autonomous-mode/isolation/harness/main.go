// Command harness makes the G-ISOLATION measurements of Feature 021 that
// need no agent and no key. It is not product code. Without -execute it only
// prints what it would do. See ../README.md.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
)

const machineName = "ai-dev-chain"

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	if os.Args[1] == "hold" { // the controller that the boundary measurement kills
		if err := hold(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "hold:", err)
			os.Exit(1)
		}
		return
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	execute := fs.Bool("execute", false, "make the measurement; needs the owner's authorization")
	out := fs.String("out", "", "a new directory for the report")
	memory := fs.Int("memory", 8192, "machine: memory in MiB")
	_ = fs.Parse(os.Args[2:])

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var run func(context.Context, *report) error
	switch os.Args[1] {
	case "machine":
		run = func(ctx context.Context, r *report) error { return machine(ctx, r, *memory) }
	case "boundary":
		run = boundary
	case "cleanup":
		run = cleanup
	default:
		usage()
	}
	if !*execute {
		fmt.Printf("%s\n\nNothing was done. Add -execute, with the owner's authorization, to do it.\n", plans[os.Args[1]])
		return
	}
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		fatal(fmt.Errorf("not supported on %s", runtime.GOOS))
	}
	r, err := newReport(os.Args[1], *out)
	if err != nil {
		fatal(err)
	}
	runErr := run(ctx, r)
	if runErr != nil {
		r.add("run", "The measurement itself", statusError, "it completes", runErr.Error())
	}
	if err := r.save(); err != nil {
		fatal(err)
	}
	if n := r.bad(); n > 0 {
		fatal(fmt.Errorf("%d item(s) failed or could not be measured", n))
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: harness machine|boundary|cleanup [-execute] [-out DIR]")
	os.Exit(2)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "harness:", err)
	os.Exit(1)
}

var plans = map[string]string{
	"machine": strings.TrimSpace(`
machine (macOS only) would:
  1. refuse if a machine named ai-dev-chain exists;
  2. run: podman machine init --cpus 4 --memory 8192 --disk-size 40 --volume "" --update-connection=false ai-dev-chain
     (downloads Podman's machine image, about 1 GB, unless it is cached);
  3. run: podman machine start --update-connection=false ai-dev-chain
  4. read the machine's mounts from its configuration and from inside it;
  5. check that the default connection and the other machines did not change.
The machine is left running for the boundary measurement.`),
	"boundary": strings.TrimSpace(`
boundary would, in the running ai-dev-chain machine (macOS) or the user's
rootless Podman (Linux):
  1. build the probe with the local Go toolchain and import a one-file image;
  2. create, start and remove containers and volumes named aidev-iso-*, with
     the options of contracts/boundary.md;
  3. try from inside to reach the network, the helper and protected files,
     to outlive a step and to exceed the limits (at most 512 MiB of memory,
     128 processes and 2 CPUs per container);
  4. remove everything it created.
No agent runs and no key is used. If the isolation failed, the network probes
would send one DNS query or an empty connection to 8.8.8.8, 1.1.1.1 and
2606:4700:4700::1111.`),
	"cleanup": strings.TrimSpace(`
cleanup would remove every container, volume and image that carries the
label aidev.isolation=1, left by an interrupted boundary measurement. It does
not touch the machine.`),
}
