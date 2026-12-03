//go:build !cgo && !windows

// Package card provides a PC/SC stub when CGO/libpcsclite is unavailable.
// Profile decode/encode/export (the converter) does not need a live reader;
// card I/O APIs return a clear error instead of failing the link.
package card

import "fmt"

// Reader is a placeholder when PC/SC is not linked.
type Reader struct {
	name string
	atr  []byte
}

func errNoPCSC(op string) error {
	return fmt.Errorf("%s: PC/SC unavailable (rebuild with CGO_ENABLED=1 and libpcsclite on this platform)", op)
}

// ListReaders returns an error when PC/SC is not linked.
func ListReaders() ([]string, error) {
	return nil, errNoPCSC("ListReaders")
}

// Connect returns an error when PC/SC is not linked.
func Connect(readerIndex int) (*Reader, error) {
	return nil, errNoPCSC("Connect")
}

// ConnectFirst returns an error when PC/SC is not linked.
func ConnectFirst() (*Reader, error) {
	return nil, errNoPCSC("ConnectFirst")
}

// Transmit returns an error when PC/SC is not linked.
func (r *Reader) Transmit(apdu []byte) ([]byte, error) {
	return nil, errNoPCSC("Transmit")
}

// Close is a no-op for the stub reader.
func (r *Reader) Close() error {
	return nil
}

// Name returns the stub reader name.
func (r *Reader) Name() string {
	return r.name
}

// ATR returns the stub ATR bytes.
func (r *Reader) ATR() []byte {
	return r.atr
}

// ATRHex returns the ATR as hex (empty for stub).
func (r *Reader) ATRHex() string {
	return fmt.Sprintf("%X", r.atr)
}

// Reconnect returns an error when PC/SC is not linked.
func (r *Reader) Reconnect(cold bool) error {
	return errNoPCSC("Reconnect")
}
