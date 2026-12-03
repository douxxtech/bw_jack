// Package alsa provides helper functions to work with the system ALSA.
package alsa

import (
	"strconv"
	"strings"

	"charm.land/log/v2"
	"github.com/douxxtech/bw_jack/internal/parser"
	"github.com/gen2brain/alsa"
)

// TODO(douxxtech): switch hw: for plughw:. Not done because the current alsa lib doesnt support it :-:

// Defaults used when picking and opening the ALSA device.
const (
	DEVICE_NAME = "bcm2835 Headphones"
	FALLBACK    = "hw:0,0"
	PERIOD_SIZE = 4096
)

// AlsaConfig holds everything needed to open a device and play audio on it.
// It embeds the parsed flags, so their fields can be used directly (cfg.Rate).
type AlsaConfig struct {
	Device string
	parser.ParsedFlags
}

// AlsaCard represents a short reformatted version of [alsa.SoundCard] with the values used by the program.
type AlsaCard struct {
	ID   int
	Name string
}

// FindAlsaDevice returns a string representing the full ALSA name of the device to stream audio to.
// It takes a log parameter to provide additional information to the user.
func FindAlsaDevice(log *log.Logger) (string, error) {
	var cards, err = GetCards()
	if err != nil {
		return "", err
	}

	var name string

	for _, card := range cards {
		if card.Name == DEVICE_NAME {
			name = "hw:" + strconv.Itoa(card.ID) + ",0"
			log.Infof("Found ALSA device '%v' at card %v\n", DEVICE_NAME, card.ID)
			break
		}
	}

	if name == "" {
		log.Warnf("Device '%v' not found, falling back to %v", DEVICE_NAME, FALLBACK)
		name = FALLBACK
	}

	return name, nil
}

// GetCards returns a slice of AlsaCard corresponding to the available ALSA cards on the system.
func GetCards() ([]AlsaCard, error) {
	var cards []AlsaCard

	var entries, err = alsa.EnumerateCards()
	if err != nil {
		return cards, err
	}

	for _, card := range entries {
		var cardName string
		split := strings.Split(card.Description, " - ")
		if len(split) > 1 {
			cardName = split[1]
		} else {
			cardName = split[0]
		}

		cards = append(cards, AlsaCard{
			ID:   card.ID,
			Name: cardName,
		})
	}

	return cards, nil
}

// OpenDevice opens the device specified in cfg and returns a pointer to an alsa.PCM instance.
// This function can only be called once and the PCM has to be closed afterwards using CloseDevice(pcm).
func OpenDevice(cfg *AlsaConfig) (*alsa.PCM, error) {
	config := alsa.Config{
		PeriodSize:  PERIOD_SIZE,
		PeriodCount: 4,
		Channels:    uint32(cfg.Channels),
		Rate:        uint32(cfg.Rate),
		Format:      alsa.SNDRV_PCM_FORMAT_S16_LE,
	}

	pcm, err := alsa.PcmOpenByName(cfg.Device, alsa.PCM_OUT, &config)
	if err != nil {
		return &alsa.PCM{}, err
	}

	return pcm, nil
}

// CloseDevice drains the buffer of the given pcm and closes it.
func CloseDevice(pcm *alsa.PCM) {
	pcm.Drain()
	pcm.Close()
}
