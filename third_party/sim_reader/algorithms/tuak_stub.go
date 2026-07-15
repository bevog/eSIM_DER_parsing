//go:build !cgo

package algorithms

import "fmt"

// TUAK implements a stub when CGO is unavailable (no gcc/MinGW).
// Full TUAK crypto needs algorithms/tuak.go compiled with CGO.
type TUAK struct{}

// NewTUAK creates a TUAK instance. Crypto operations fail without CGO.
func NewTUAK() *TUAK {
	return &TUAK{}
}

func tuakCGORequired() error {
	return fmt.Errorf("TUAK authentication requires CGO (install gcc/MinGW and rebuild with CGO_ENABLED=1)")
}

func (t *TUAK) ComputeTOPC(input *Variables) error  { return tuakCGORequired() }
func (t *TUAK) ComputeF1(input *Variables) error    { return tuakCGORequired() }
func (t *TUAK) ComputeF1s(input *Variables) error   { return tuakCGORequired() }
func (t *TUAK) ComputeF2345(input *Variables) error { return tuakCGORequired() }
func (t *TUAK) ComputeF5s(input *Variables) error   { return tuakCGORequired() }
