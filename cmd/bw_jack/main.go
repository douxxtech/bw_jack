package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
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

	device, err := alsa.FindAlsaDevice(log)
	if err != nil {
		log.Error("An error occurred while trying to find an ALSA device: " + err.Error() + "\n")
		return 1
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

	fmt.Printf("Usage: %v -audio <file|-> [-rate N] [-channels N] [-loop] [-raw] [-list]", cmd)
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
