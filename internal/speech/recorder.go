package speech

import (
	"errors"
	"io"
	"sync"
	"time"

	"github.com/egoist/mygo/plugins/audiocapture"
)

// memWriteSeeker stores WAV bytes purely in memory (never touches disk).
type memWriteSeeker struct {
	buf []byte
	pos int64
}

func (m *memWriteSeeker) Write(p []byte) (int, error) {
	end := int(m.pos) + len(p)
	if end > len(m.buf) {
		grow := make([]byte, end)
		copy(grow, m.buf)
		m.buf = grow
	}
	copy(m.buf[m.pos:], p)
	m.pos = int64(end)
	return len(p), nil
}

func (m *memWriteSeeker) Seek(offset int64, whence int) (int64, error) {
	var next int64
	switch whence {
	case io.SeekStart:
		next = offset
	case io.SeekCurrent:
		next = m.pos + offset
	case io.SeekEnd:
		next = int64(len(m.buf)) + offset
	default:
		return 0, errors.New("invalid whence")
	}
	if next < 0 {
		return 0, errors.New("negative seek")
	}
	m.pos = next
	return next, nil
}

// Recorder captures 16kHz mono PCM16 WAV purely in RAM using MyGo's zero-CGO audiocapture plugin.
type Recorder struct {
	mu      sync.Mutex
	rec     *audiocapture.Recorder
	wav     *audiocapture.WAVWriter
	mem     *memWriteSeeker
	started time.Time
	active  bool
}

// Start opens the default microphone and begins in-memory capture.
func (r *Recorder) Start(onLevel func(float32), onError func(error)) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.active {
		return nil
	}

	mem := &memWriteSeeker{buf: make([]byte, 0, 64*1024)}
	wav, err := audiocapture.NewWAVWriter(mem, audiocapture.PresetSpeech, audiocapture.WAVPCM16)
	if err != nil {
		return err
	}

	rec, err := audiocapture.Open(audiocapture.Options{
		Format:   audiocapture.PresetSpeech, // 16 kHz mono
		HighPass: true,
		OnSamples: func(samples []float32, _ audiocapture.FrameInfo) {
			_ = wav.WriteFloat32(samples)
		},
		OnLevel: func(lv audiocapture.Level) {
			if onLevel != nil {
				onLevel(lv.RMS)
			}
		},
		OnError: onError,
	})
	if err != nil {
		_ = wav.Close()
		return err
	}
	if err := rec.Start(); err != nil {
		_ = rec.Close()
		_ = wav.Close()
		return err
	}

	r.rec = rec
	r.wav = wav
	r.mem = mem
	r.started = time.Now()
	r.active = true
	return nil
}

// Stop releases the microphone immediately and returns the finalized WAV bytes and duration.
func (r *Recorder) Stop() ([]byte, time.Duration, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.active {
		return nil, 0, nil
	}
	r.active = false
	dur := time.Since(r.started)
	if r.rec != nil {
		_ = r.rec.Stop()
		_ = r.rec.Close()
		r.rec = nil
	}
	if r.wav != nil {
		_ = r.wav.Close()
		r.wav = nil
	}
	var data []byte
	if r.mem != nil {
		data = append([]byte(nil), r.mem.buf...)
		r.mem = nil
	}
	return data, dur, nil
}

// Cancel stops and discards the recording without returning audio.
func (r *Recorder) Cancel() {
	_, _, _ = r.Stop()
}

// Active reports whether microphone capture is currently running.
func (r *Recorder) Active() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.active
}
