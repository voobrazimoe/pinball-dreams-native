//go:build recomp

package main

import (
	"fmt"
	"os"
)

func report(err error) { fmt.Fprintln(os.Stderr, err) }
