package client

import ()

type LockStatus uint
const (
	Locked LockStatus = iota + 1
	Unlocked
)

type Channel struct {
	ID uint
	Number uint
	LockStatus LockStatus
	Frequency float32
	Power float32
}

type DownstreamChannel struct {
	Channel
	Modulation string // TODO custom type?
	SNR float32
	Corrected uint
	Uncorrected uint
}

type UpstreamChannel struct {
	Channel
	USType string // TODO custom type
	SymbolRate uint
}

func (self Client) GetDownstreamChannels() ([]DownstreamChannel, error) {
	var channels []DownstreamChannel
	var err error

	// TODO

	return channels, err
}

func (self Client) GetUpstreamChannels() ([]UpstreamChannel, error) {
	var channels []UpstreamChannel
	var err error

	// TODO

	return channels, err
}
