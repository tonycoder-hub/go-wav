package wav

import (
	"fmt"
	"io"
)

const (
	AudioFormatPCM       = 1
	AudioFormatIEEEFloat = 3
	AudioFormatALaw      = 6
	AudioFormatMULaw     = 7
)

type WavFormat struct {
	AudioFormat   uint16
	NumChannels   uint16
	SampleRate    uint32
	ByteRate      uint32
	BlockAlign    uint16
	BitsPerSample uint16
}

type WavData struct {
	io.Reader
	Size uint32
	pos  uint32
}

type Sample struct {
	Values [2]int
}

// checkChannelCount reports an error when n cannot be stored in Sample.Values.
// Zero is rejected as well: a 0-channel header has a zero block align, and
// ReadSamples would divide by that.
func checkChannelCount(n int) error {
	maxChannels := len(Sample{}.Values)
	if n > 0 && n <= maxChannels {
		return nil
	}
	return fmt.Errorf("wav: %d channels not supported (max %d)", n, maxChannels)
}
