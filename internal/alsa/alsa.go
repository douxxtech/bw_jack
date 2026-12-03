package alsa

import (
	"strconv"
	"strings"

	"charm.land/log/v2"
	"github.com/douxxtech/bw_jack/internal/parser"
	"github.com/gen2brain/alsa"
)

// TODO: switch hw: for plughw:. Not done because the current alsa lib doesnt support it :-:
const (
	DEVICE_NAME = "bcm2835 Headphones"
	FALLBACK    = "hw:0,0"
	PERIOD_SIZE = 4096
)

type AlsaConfig struct {
	Device string
	parser.ParsedFlags
}

type AlsaCard struct {
	ID   int
	Name string
}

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

func CloseDevice(pcm *alsa.PCM) {
	pcm.Drain()
	pcm.Close()
}
