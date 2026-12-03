package alsa

// AlsaMessage represents a message sent by the alsa goroutines to the caller.
type AlsaMessage struct {
	Log      string // A short informative message.
	Err      error  // An error indicating an exit.
	ExitCode int    // The exit code to use when exiting the main program.
}
