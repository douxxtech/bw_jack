# bw_jack

ALSA audio backend for [BotWave](https://github.com/dpipstudio/botwave).

Instead of the default `bw_custom` backend (which streams via GPIO FM + RDS), `bw_jack` routes audio directly through the system's ALSA/JACK output. Originally built to pipe audio into a walkie-talkie on a Raspberry Pi 3B, but works with anything ALSA can talk to.

<div align="center">
<img src="./talkie_broadcast.png" width=300>

> Audio being broadcasted with a talkie walkie using bw_jack
</div>

## Build & Dependencies

### Prebuilt binaries

Grab the archive matching your architecture from the [releases page](https://github.com/douxxtech/bw_jack/releases):

| Architecture | Archive | Typical device |
| --- | --- | --- |
| `x86_64` | `bw_jack_x86_64.tar.gz` | Most PCs |
| `i686` | `bw_jack_i686.tar.gz` | 32-bit PCs |
| `aarch64` | `bw_jack_aarch64.tar.gz` | Raspberry Pi 3/4/5 (64-bit OS) |
| `armv7l` | `bw_jack_armv7l.tar.gz` | Raspberry Pi 2/3/4 (32-bit OS) |
| `armv6l` | `bw_jack_armv6l.tar.gz` | Raspberry Pi Zero / 1 |

```bash
tar -xzf bw_jack_<arch>.tar.gz

```

### Building from source

You only need a recent [Go toolchain](https://go.dev/dl/) (version 1.27):

```bash
CGO_ENABLED=0 go build -trimpath -o bw_jack ./cmd/bw_jack

```

## Installation & Configuration

### 1. Place the Binary

Download the latest release for your architecture straight into the BotWave backends directory:

```bash
sudo mkdir -p /opt/BotWave/backends/bw_jack && curl -fsSL "https://github.com/douxxtech/bw_jack/releases/latest/download/bw_jack_$(uname -m).tar.gz" | sudo tar -xz -C /opt/BotWave/backends/bw_jack bw_jack

```

Or, if you built it from source or extracted the archive yourself:

```bash
sudo mkdir -p /opt/BotWave/backends/bw_jack
sudo cp bw_jack /opt/BotWave/backends/bw_jack/bw_jack

```

### 2. Register & Update the Backend Cache

To configure `bw_jack`, you must force BotWave to bypass its cache and register the new binary path during a broadcast session.

Run the following command to start `bw-local` with the required environment variables:

```bash
BACKEND_BYPASS_CACHE=true BACKEND_PATH=/opt/BotWave/backends/bw_jack/bw_jack TALK=true sudo -E bw-local

```

Once the `bw-local` shell opens, **start a broadcast** to successfully update the backend manager's cache:

```text
start <any audio file>

```

> [!NOTE]
> After this initial broadcast is completed, the path is permanently cached. You can now run `sudo bw-local` normally in future sessions without needing to pass the environment variables again.

## Usage

While `bw_jack` is typically invoked by BotWave automatically, you can also run it standalone:

```bash
bw_jack -audio <file|-> [-card NAME] [-rate N] [-channels N] [-loop] [-raw] [-list]
```

### Arguments

| Flag | Default | Description |
| --- | --- | --- |
| `-audio <path>` | *(required, unless `-list`)* | Audio file to play, or `-` to read from stdin |
| `-card NAME` | `bcm2835 Headphones`, then `hw:0,0` | Name of the ALSA card to play on (as shown by `-list`) |
| `-rate N` | `48000` | Sample rate (stdin/raw mode only, WAV files use their own rate) |
| `-channels N` | `2` | Channel count |
| `-loop` | off | Loop the file indefinitely |
| `-raw` | off | Treat file as raw S16LE PCM instead of WAV |
| `-list` | off | List the available ALSA cards and exit |

> [!NOTE]
> Files must be **WAV** (16-bit, mono or stereo). Other formats (MP3, FLAC...) aren't read directly anymore: convert them first, or pipe them through `ffmpeg` (see below).
> For a mono WAV, pass `-channels 1`, otherwise only the left channel will have sound.

### Examples

```bash
# Play a WAV file
./bw_jack -audio track.wav

# Loop a WAV file
./bw_jack -audio jingle.wav -loop

# Play a raw PCM file
./bw_jack -audio dump.raw -raw -rate 44100

# List the ALSA cards (to check that your sound card is detected)
./bw_jack -list

# Play on a specific sound card (name as shown by -list)
./bw_jack -audio track.wav -card "USB Audio Device"

# Play any format by streaming raw PCM from stdin (e.g. from ffmpeg)
ffmpeg -i input.mp3 -f s16le -ar 48000 -ac 2 - | ./bw_jack -audio -
```


## Hardware Device Targeting

By default:

- Automatically detects the `bcm2835 Headphones` card by name.
- Falls back to `hw:0,0` if the headphone card is not found.

To use a different sound card, run `bw_jack -list` to see the cards ALSA exposes on your system, then pass its name with `-card`:

```bash
./bw_jack -audio track.wav -card "<card name>"
```

> [!NOTE]
> The name must match exactly. If the card isn't found, `bw_jack` exits with an error instead of falling back to `hw:0,0`.

## License

Licensed under GPLv3.0.