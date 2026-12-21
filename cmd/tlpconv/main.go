package main

import (
	"fmt"
	"os"

	"github.com/northlighthq/tlpconv"
)

const usage = "usage: tlpconv <profile.tlp>..."

func main() {
	paths := os.Args[1:]

	if len(paths) == 0 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}

	profiles := make([]tlpconv.Profile, 0, len(paths))

	for _, path := range paths {
		profile, err := tlpconv.ParseFile(path)

		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
			os.Exit(1)
		}
		profiles = append(profiles, profile)
	}

	fmt.Print(tlpconv.Format(profiles))
}
