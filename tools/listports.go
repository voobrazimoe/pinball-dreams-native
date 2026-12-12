//go:build ignore

// Emit the exact set installed by port.Install for private application builds.
package main

import (
	"fmt"
	"strings"

	"pinballdreams/internal/port"
)

func main() { fmt.Println(strings.Join(port.Routines, ",")) }
