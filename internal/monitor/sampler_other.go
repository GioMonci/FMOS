//go:build !windows

package monitor

import "time"

// sampler is not built yet for systems other than Windows.
type sampler struct{}

func newSampler() (*sampler, error) {
	return nil, ErrNotAvailable
}

func (s *sampler) take() (Sample, time.Duration, error) {
	return Sample{}, 0, ErrNotAvailable
}

func (s *sampler) close() {}

func keepAwake() (release func()) {
	return func() {}
}
