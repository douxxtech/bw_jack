package alsa

import (
	"context"
	"fmt"
	"io"
	"os"
)

// FromStdin sends the stdin PCM stream to the ALSA device specified by cfg.
// It sends progress and errors via c and closes it when playback ends, fails or ctx is cancelled.
// This function is meant to be used in a separate goroutine.
func FromStdin(ctx context.Context, c chan<- AlsaMessage, cfg *AlsaConfig) {
	defer close(c)

	buf := make([]byte, 4096)
	file := os.Stdin

	pcm, err := OpenDevice(cfg)
	if err != nil {
		c <- AlsaMessage{
			Err:      fmt.Errorf("Failed to open ALSA device: %v", err.Error()),
			ExitCode: 1,
		}
		return
	}

	defer CloseDevice(pcm)

	c <- AlsaMessage{
		Log: fmt.Sprintf("Streaming stdin to %v...", cfg.Device),
	}

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		n, err := io.ReadFull(file, buf)
		if n > 0 {
			// :n-n%4 drops partial frames (rounds down to the nearest 4 mult)
			_, werr := pcm.Write(buf[:n-n%4])
			if werr != nil {
				c <- AlsaMessage{
					Err:      werr,
					ExitCode: 1,
				}
				return
			}
		}

		if err == io.EOF || err == io.ErrUnexpectedEOF {
			break
		}
		if err != nil {
			c <- AlsaMessage{
				Err:      err,
				ExitCode: 1,
			}
			return
		}
	}
	c <- AlsaMessage{
		Log: "Stream ended",
	}
}
