/*
bw_jack plays audio to a specific ALSA interface.
By default, it searches for the 'bcm2835 Headphones' card and plays on it.
If 'bcm2835 Headphones' is not available on the system, it defaults to the card with ID 0.

bw_jack is built to be used as a [BotWave backend], even if that also allows manual CLI usage.

Usage:

	bw_jack -audio <file|-> [-rate N] [-channels N] [-loop] [-raw] [-list]

The flags are:

	-audio string
	      Audio file to play, or '-' to read from stdin
	-card string
		  ALSA card name to use (default 'bcm2835 Headphones' / '0')
	-channels uint
	      Channel count (default 2)
	-list
	      List available ALSA cards and exit
	-loop
	      Loop the file indefinitely
	-rate uint
	      Sample rate (stdin/raw only) (default 48000)
	-raw
	      Treat file as raw S16LE PCM

[BotWave backend]: https://github.com/dpipstudio/botwave/wiki/Integrating-custom-backends
*/
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/douxxtech/bw_jack/internal/alsa"
	"github.com/douxxtech/bw_jack/internal/logger"
	"github.com/douxxtech/bw_jack/internal/parser"
)

func main() {
	os.Exit(run())
}

func run() int {
	log := logger.GetLogger()

	var parsed *parser.ParsedFlags

	parsed, err := parser.ParseFlags()
	if err != nil {
		log.Error(err.Error())
		printUsage()
		return 2
	}

	if parsed.ListCards {
		return displayCards()
	}

	var device string
	if parsed.CardName == "" {
		device, err = alsa.FindAlsaDevice(log)
		if err != nil {
			log.Error("An error occurred while trying to find an ALSA device: " + err.Error() + "\n")
			return 1
		}
	} else {
		cards, _ := alsa.GetCards()

		for _, card := range cards {
			if card.Name == parsed.CardName {
				device = "hw:" + strconv.Itoa(card.ID) + ",0"
			}
		}
	}

	if device == "" {
		log.Errorf("ALSA card '%v' not found", parsed.CardName)
		log.Info("Use '-list' to list all available cards")
		return 2
	}

	config := alsa.AlsaConfig{
		Device:      device,
		ParsedFlags: *parsed,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	var channel = make(chan alsa.AlsaMessage)

	if parsed.Audio == "-" {
		go alsa.FromStdin(ctx, channel, &config)
	} else {
		go alsa.FromFile(ctx, channel, &config)
	}

	var exitCode int
	for msg := range channel {
		if msg.Log != "" {
			log.Info(msg.Log)
		}
		if msg.Err != nil {
			log.Error(msg.Err.Error())
		}
		exitCode = msg.ExitCode
	}

	if ctx.Err() != nil {
		log.Warn("Interrupted")
		return 0
	}

	return exitCode
}

func printUsage() {
	var cmd = os.Args[0]

	fmt.Printf("Usage: %v -audio <file|-> [-card CARD] [-rate N] [-channels N] [-loop] [-raw] [-list]", cmd)
}

func displayCards() int {
	var cards, err = alsa.GetCards()
	if err != nil {
		fmt.Printf("Failed to retrieve ALSA cards: %v\n", err.Error())
		return 1
	}

	if len(cards) == 0 {
		fmt.Println("No ALSA cards available :(")
		return 0
	}

	fmt.Println("Available ALSA cards:")
	for _, card := range cards {
		fmt.Printf("  - Card %v: %v\n", card.ID, card.Name)
	}

	return 0
}
