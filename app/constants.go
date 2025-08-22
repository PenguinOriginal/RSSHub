package app

import "time"

const (
	// interval
	MinInterval = 30 * time.Second
	MaxInterval = 24 * time.Hour

	// workers
	MinWorkers = 1
	MaxWorkers = 15
)
