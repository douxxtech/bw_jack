package alsa

import (
	"context"
	"fmt"
	"io"
	"os"
)

// chunk is a piece of stdin data, along with the error that ended its read (if any).
type chunk struct {
	data []byte
	err  error
}

// readStdin reads stdin in blocks of size bytes and sends them on the returned channel.
// It runs in its own goroutine so a blocked read can't prevent the caller from seeing ctx.Done().
// The goroutine stops after the first read error (EOF included), or when ctx is cancelled.
func readStdin(ctx context.Context, size int) <-chan chunk {
	reads := make(chan chunk)

	go func() {
		for {
			buf := make([]byte, size)
			n, err := io.ReadFull(os.Stdin, buf)

			select {
			case reads <- chunk{data: buf[:n], err: err}:
			case <-ctx.Done():
				return
			}

			if err != nil {
				return
			}
		}
	}()

	return reads
}

// FromStdin sends the stdin PCM stream to the ALSA device specified by cfg.
// It sends progress and errors via c and closes it when playback ends, fails or ctx is cancelled.
// This function is meant to be used in a separate goroutine.
func FromStdin(ctx context.Context, c chan<- AlsaMessage, cfg *AlsaConfig) {
	defer close(c)

	pcm, err := OpenDevice(cfg)
	if err != nil {
		c <- AlsaMessage{
			Err:      fmt.Errorf("failed to open ALSA device: %v", err.Error()),
			ExitCode: 1,
		}
		return
	}

	defer CloseDevice(pcm)

	c <- AlsaMessage{
		Log: fmt.Sprintf("Streaming stdin to %v...", cfg.Device),
	}

	reads := readStdin(ctx, 4096)

	for {
		var r chunk

		select {
		case <-ctx.Done():
			return
		case r = <-reads:
		}

		n := len(r.data)
		if n > 0 {
			// :n-n%4 drops partial frames (rounds down to the nearest 4 mult)
			_, werr := pcm.Write(r.data[:n-n%4])
			if werr != nil {
				c <- AlsaMessage{
					Err:      werr,
					ExitCode: 1,
				}
				return
			}
		}

		if r.err == io.EOF || r.err == io.ErrUnexpectedEOF {
			break
		}
		if r.err != nil {
			c <- AlsaMessage{
				Err:      r.err,
				ExitCode: 1,
			}
			return
		}
	}

	c <- AlsaMessage{
		Log: "Stream ended",
	}
}
