// Package parser provides simple CLI parsing helpers using the builtin flag package.
package parser

import (
	"errors"
	"flag"
	"os"
	"strings"
)

// ParsedFlags represents the information the user passed to the program.
type ParsedFlags struct {
	Audio     string // Path to the audio file, or "-" to read from stdin.
	CardName  string // The ALSA card name to use instead of the default.
	Rate      uint   // Sample rate in Hz (stdin/raw only).
	Channels  uint   // Channel count.
	Loop      bool   // Whether to loop the file indefinitely.
	Raw       bool   // Whether the file is raw S16LE PCM.
	ListCards bool   // Whether to list ALSA cards and exit.
}

// ParseFlags returns a ParsedFlags instance pointer with the settings the user provided.
// It registers the flags on the global [flag.CommandLine], so it can only be called once.
// Unknown flags and positional arguments are silently ignored, and -audio is required unless -list is set.
// The returned error is non-nil if the program should display the error, usage help, and exit with code 2.
func ParseFlags() (*ParsedFlags, error) {
	var parsed ParsedFlags

	flag.StringVar(&parsed.Audio, "audio", "", "Audio file to play, or '-' to read from stdin")
	flag.StringVar(&parsed.CardName, "card", "", "ALSA card name to use (default 'bcm2835 Headphones' / '0')")
	flag.UintVar(&parsed.Rate, "rate", 48000, "Sample rate (stdin/raw only)")
	flag.UintVar(&parsed.Channels, "channels", 2, "Channel count")
	flag.BoolVar(&parsed.Loop, "loop", false, "Loop the file indefinitely")
	flag.BoolVar(&parsed.Raw, "raw", false, "Treat file as raw S16LE PCM")
	flag.BoolVar(&parsed.ListCards, "list", false, "List available ALSA cards and exit")

	flag.CommandLine.Parse(filterArgs(os.Args[1:]))

	if parsed.Audio == "" && !parsed.ListCards {
		return nil, errors.New("-audio is not provided")
	}

	return &parsed, nil
}

func filterArgs(args []string) []string {
	var kept []string

	for i := 0; i < len(args); i++ {
		if !strings.HasPrefix(args[i], "-") {
			continue
		}

		name, _, hasValue := strings.Cut(strings.TrimLeft(args[i], "-"), "=")
		f := flag.Lookup(name)
		if f == nil {
			continue
		}

		kept = append(kept, args[i])

		// non-bool flags take the next arg as their value (unless it was -flag=value)
		bf, isBool := f.Value.(interface{ IsBoolFlag() bool })
		if !hasValue && !(isBool && bf.IsBoolFlag()) && i+1 < len(args) {
			i++
			kept = append(kept, args[i])
		}
	}

	return kept
}
