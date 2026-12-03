package parser

import (
	"errors"
	"flag"
	"os"
	"strings"
)

type ParsedFlags struct {
	Audio     string
	Rate      uint
	Channels  uint
	Loop      bool
	Raw       bool
	ListCards bool
}

func ParseFlags() (*ParsedFlags, error) {
	var parsed ParsedFlags

	flag.StringVar(&parsed.Audio, "audio", "", "Audio file to play, or '-' to read from stdin")
	flag.UintVar(&parsed.Rate, "rate", 48000, "Sample rate (stdin/raw only)")
	flag.UintVar(&parsed.Channels, "channels", 2, "Channel count")
	flag.BoolVar(&parsed.Loop, "loop", false, "Loop the file indefinitely")
	flag.BoolVar(&parsed.Raw, "raw", false, "Treat file as raw S16LE PCM")
	flag.BoolVar(&parsed.ListCards, "list", false, "List available ALSA cards and exit")

	flag.CommandLine.Parse(filterArgs(os.Args[1:]))

	if parsed.Audio == "" {
		return nil, errors.New("-audio is not provided.")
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
