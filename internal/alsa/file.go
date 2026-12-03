package alsa

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/youpy/go-wav"
)

func FromFile(context context.Context, channel chan AlsaMessage, cfg *AlsaConfig) {
	defer close(channel)

	file, err := os.Open(cfg.Audio)
	if err != nil {
		channel <- AlsaMessage{
			Err:      fmt.Errorf("Failed to open audio file: %v", err.Error()),
			ExitCode: 1,
		}
		return
	}

	defer file.Close()

	channel <- AlsaMessage{
		Log: fmt.Sprintf("Playing %v to %v...", cfg.Audio, cfg.Device),
	}

	if cfg.Raw {
		fromRawFile(context, channel, file, cfg)
	} else {
		fromWavFile(context, channel, file, cfg)
	}
}

func fromWavFile(ctx context.Context, c chan AlsaMessage, file *os.File, cfg *AlsaConfig) {
	format, err := wav.NewReader(file).Format()
	if err != nil {
		c <- AlsaMessage{
			Err:      fmt.Errorf("Not a valid wav file: %w", err),
			ExitCode: 1,
		}
		return
	}

	if format.NumChannels > 2 || format.BitsPerSample != 16 {
		c <- AlsaMessage{
			Err:      fmt.Errorf("Unsupported wav: %v channels, %v bits (need mono/stereo 16 bit)", format.NumChannels, format.BitsPerSample),
			ExitCode: 1,
		}
		return
	}

	cfg.Rate = uint(format.SampleRate)

	pcm, err := OpenDevice(cfg)
	if err != nil {
		c <- AlsaMessage{
			Err:      fmt.Errorf("Failed to open ALSA device: %v", err.Error()),
			ExitCode: 1,
		}
		return
	}

	defer CloseDevice(pcm)

	var reader *wav.Reader
	for loop := 1; true; loop++ {
		_, err := file.Seek(0, io.SeekStart)
		if err != nil {
			c <- AlsaMessage{
				Err:      err,
				ExitCode: 1,
			}
			return
		}

		reader = wav.NewReader(file)

		if cfg.Loop {
			c <- AlsaMessage{
				Log: fmt.Sprintf("Loop #%v", loop),
			}
		}

		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			samples, err := reader.ReadSamples()
			if err == io.EOF {
				break
			}

			if err != nil {
				c <- AlsaMessage{
					Err:      err,
					ExitCode: 1,
				}
				return
			}

			out := make([]int16, 0, len(samples)*int(cfg.Channels))
			for _, it := range samples {
				for i := 0; i < int(cfg.Channels); i++ {
					out = append(out, int16(it.Values[i]))
				}
			}

			_, err = pcm.Write(out)
			if err != nil {
				c <- AlsaMessage{
					Err:      err,
					ExitCode: 1,
				}
				return
			}
		}

		c <- AlsaMessage{
			Log: "Playback finished",
		}

		if !cfg.Loop {
			break
		}
	}
}

func fromRawFile(ctx context.Context, c chan AlsaMessage, file *os.File, cfg *AlsaConfig) {
	buf := make([]byte, 4096)

	pcm, err := OpenDevice(cfg)
	if err != nil {
		c <- AlsaMessage{
			Err:      fmt.Errorf("Failed to open ALSA device: %v", err.Error()),
			ExitCode: 1,
		}
		return
	}

	defer CloseDevice(pcm)

	for loop := 1; true; loop++ {
		_, err := file.Seek(0, io.SeekStart)
		if err != nil {
			c <- AlsaMessage{
				Err:      err,
				ExitCode: 1,
			}
			return
		}

		if cfg.Loop {
			if cfg.Loop {
				c <- AlsaMessage{
					Log: fmt.Sprintf("Loop #%v", loop),
				}
			}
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
			Log: "Playback finished",
		}

		if !cfg.Loop {
			break
		}
	}
}
