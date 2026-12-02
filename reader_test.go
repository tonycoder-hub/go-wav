package wav

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"io/ioutil"
	"math"
	"os"
	"testing"

	"gotest.tools/assert"
)

func TestRead(t *testing.T) {
	blockAlign := 4

	file, err := fixtureFile("a.wav")
	if err != nil {
		t.Fatalf("Failed to open fixture file")
	}

	reader := NewReader(file)
	fmt, err := reader.Format()
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, AudioFormatPCM, int(fmt.AudioFormat))
	assert.Equal(t, 2, int(fmt.NumChannels))
	assert.Equal(t, 44100, int(fmt.SampleRate))
	assert.Equal(t, 44100*4, int(fmt.ByteRate))
	assert.Equal(t, blockAlign, int(fmt.BlockAlign))
	assert.Equal(t, 16, int(fmt.BitsPerSample))

	duration, err := reader.Duration()
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "1.381496598s", duration.String())

	samples, err := reader.ReadSamples(1)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 1, len(samples))

	sample := samples[0]

	assert.Equal(t, 318, reader.IntValue(sample, 0))
	assert.Equal(t, 289, reader.IntValue(sample, 1))
	assert.Assert(t, math.Abs(reader.FloatValue(sample, 0)-0.009705) <= 0.0001)
	assert.Assert(t, math.Abs(reader.FloatValue(sample, 1)-0.008820) <= 0.0001)

	bytes, err := ioutil.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, len(bytes), int(reader.WavData.Size)-(1*blockAlign))

	t.Logf("Data size: %d", len(bytes))
}

func TestReadMulaw(t *testing.T) {
	blockAlign := 1

	file, err := fixtureFile("mulaw.wav")
	if err != nil {
		t.Fatalf("Failed to open fixture file")
	}

	reader := NewReader(file)
	fmt, err := reader.Format()
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, AudioFormatMULaw, int(fmt.AudioFormat))
	assert.Equal(t, 1, int(fmt.NumChannels))
	assert.Equal(t, 8000, int(fmt.SampleRate))
	assert.Equal(t, 8000, int(fmt.ByteRate))
	assert.Equal(t, blockAlign, int(fmt.BlockAlign))
	assert.Equal(t, 8, int(fmt.BitsPerSample))

	duration, err := reader.Duration()
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "4.59125s", duration.String())

	samples, err := reader.ReadSamples(1)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 1, len(samples))

	bytes, err := ioutil.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, len(bytes), int(reader.WavData.Size)-(1*blockAlign))

	t.Logf("Data size: %d", len(bytes))
}

func TestReadAlaw(t *testing.T) {
	blockAlign := 1

	file, err := fixtureFile("alaw.wav")
	if err != nil {
		t.Fatalf("Failed to open fixture file")
	}

	reader := NewReader(file)
	fmt, err := reader.Format()
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, AudioFormatALaw, int(fmt.AudioFormat))
	assert.Equal(t, 1, int(fmt.NumChannels))
	assert.Equal(t, 8000, int(fmt.SampleRate))
	assert.Equal(t, 8000, int(fmt.ByteRate))
	assert.Equal(t, blockAlign, int(fmt.BlockAlign))
	assert.Equal(t, 8, int(fmt.BitsPerSample))

	duration, err := reader.Duration()
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "4.59125s", duration.String())

	samples, err := reader.ReadSamples(1)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 1, len(samples))

	bytes, err := ioutil.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, len(bytes), int(reader.WavData.Size)-(1*blockAlign))

	t.Logf("Data size: %d", len(bytes))
}

func TestReadSamplesChannelCount(t *testing.T) {
	maxChannels := len(Sample{}.Values)

	t.Run("mono", func(t *testing.T) {
		reader := NewReader(pcm16(1, []int16{1000, -1000}))
		samples, err := reader.ReadSamples(2)
		assert.NilError(t, err)
		assert.Equal(t, 2, len(samples))
		assert.Equal(t, Sample{Values: [2]int{1000, 0}}, samples[0])
		assert.Equal(t, Sample{Values: [2]int{-1000, 0}}, samples[1])
		assert.Equal(t, 1000, reader.IntValue(samples[0], 0))
		assert.Equal(t, 0, reader.IntValue(samples[0], 1))
	})

	t.Run("stereo", func(t *testing.T) {
		reader := NewReader(pcm16(2, []int16{10, -20, 30, -40}))
		samples, err := reader.ReadSamples(2)
		assert.NilError(t, err)
		assert.Equal(t, 2, len(samples))
		assert.Equal(t, Sample{Values: [2]int{10, -20}}, samples[0])
		assert.Equal(t, Sample{Values: [2]int{30, -40}}, samples[1])
		assert.Equal(t, 10, reader.IntValue(samples[0], 0))
		assert.Equal(t, -20, reader.IntValue(samples[0], 1))
		assert.Assert(t, math.Abs(reader.FloatValue(samples[0], 0)-10.0/32768.0) <= 0.0001)
		assert.Assert(t, math.Abs(reader.FloatValue(samples[0], 1)-(-20.0/32768.0)) <= 0.0001)
	})

	for _, channels := range []uint16{3, 6} {
		channels := channels
		t.Run(fmt.Sprintf("%dch", channels), func(t *testing.T) {
			// Two frames, so a channel past Values is actually indexed on the old code.
			samplesIn := make([]int16, int(channels)*2)
			for i := range samplesIn {
				samplesIn[i] = int16(i + 1)
			}
			reader := NewReader(pcm16(channels, samplesIn))
			samples, err := reader.ReadSamples(2)
			assert.Equal(t, 0, len(samples))
			assert.Error(t, err, fmt.Sprintf("wav: %d channels not supported (max %d)", channels, maxChannels))
		})
	}

	t.Run("0ch", func(t *testing.T) {
		reader := NewReader(bytes.NewReader(zeroChannelPCM()))
		samples, err := reader.ReadSamples(1)
		assert.Equal(t, 0, len(samples))
		assert.Error(t, err, fmt.Sprintf("wav: 0 channels not supported (max %d)", maxChannels))
	})
}

func TestIntValueOutOfRangeChannel(t *testing.T) {
	reader := NewReader(pcm16(1, []int16{42}))
	samples, err := reader.ReadSamples(1)
	assert.NilError(t, err)
	assert.Equal(t, 42, reader.IntValue(samples[0], 0))
	assert.Equal(t, 0, reader.IntValue(samples[0], 2))
	assert.Equal(t, 0.0, reader.FloatValue(samples[0], 2))
}

// pcm16 builds a 16-bit little-endian PCM WAV. samples is interleaved.
// Channel counts the writer cannot store are still given a real data chunk
// so ReadSamples reaches the per-channel index on the unfixed code.
func pcm16(numChannels uint16, samples []int16) *bytes.Reader {
	frames := len(samples) / int(numChannels)
	buf := &bytes.Buffer{}
	NewWriter(buf, uint32(frames), numChannels, 8000, 16)
	for _, sample := range samples[:frames*int(numChannels)] {
		binary.Write(buf, binary.LittleEndian, sample)
	}
	return bytes.NewReader(buf.Bytes())
}

// zeroChannelPCM is a 16-bit header with NumChannels and BlockAlign set to 0.
// The RIFF size is 44, not the spec value 36, so go-riff's offset < fileSize
// scan includes the empty data chunk. ReadSamples then divides by BlockAlign.
func zeroChannelPCM() []byte {
	const (
		bitsPerSample = uint16(16)
		sampleRate    = uint32(8000)
	)
	buf := &bytes.Buffer{}
	buf.WriteString("RIFF")
	binary.Write(buf, binary.LittleEndian, uint32(44))
	buf.WriteString("WAVE")
	buf.WriteString("fmt ")
	binary.Write(buf, binary.LittleEndian, uint32(16))
	binary.Write(buf, binary.LittleEndian, uint16(AudioFormatPCM))
	binary.Write(buf, binary.LittleEndian, uint16(0))
	binary.Write(buf, binary.LittleEndian, sampleRate)
	binary.Write(buf, binary.LittleEndian, uint32(0))
	binary.Write(buf, binary.LittleEndian, uint16(0))
	binary.Write(buf, binary.LittleEndian, bitsPerSample)
	buf.WriteString("data")
	binary.Write(buf, binary.LittleEndian, uint32(0))
	return buf.Bytes()
}

func BenchmarkReadSamples(b *testing.B) {
	n := []uint32{1, 10, 100, 1000, 2000, 3000, 5000, 8000, 10000, 20000, 40000}

	var t int

	for _, numSamples := range n {
		b.Run(fmt.Sprintf("%d", numSamples), func(b *testing.B) {
			for i := 0; i < b.N; i++ {

				file, _ := os.Open("./files/a.wav")
				reader := NewReader(file)

				for {
					samples, err := reader.ReadSamples(numSamples)
					if err == io.EOF {
						break
					}
					for _, sample := range samples {
						t += reader.IntValue(sample, 0)
						t += reader.IntValue(sample, 1)
					}
				}
			}
		})
	}
}
