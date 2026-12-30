//go:build linux

// Command probe is the measurement stand-in for ai-dev-boundary and for an
// agent. It is not product code. Its modes:
//
//	step     PID 1 of an agent container: seed, forward, run, kill, export
//	socket   the proxy container's stand-in: an echo server on the egress
//	         socket, with no key and no outgoing connection
//	enter    drops every privilege and executes the agent (used by step)
//	agent    the scripted agent
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: probe step|socket|enter|agent")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "step":
		err = step()
	case "socket":
		err = socket()
	case "enter":
		err = enter(os.Args[2:])
	case "agent":
		err = agent(os.Args[2:])
	default:
		err = fmt.Errorf("unknown mode %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "probe:", err)
		os.Exit(1)
	}
}
