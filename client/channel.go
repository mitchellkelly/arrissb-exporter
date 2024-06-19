package client

import (
	"golang.org/x/net/html"
)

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

func (self *DownstreamChannel) UnmarshalHTML(node html.Node) error {
	return nil // TODO
}

type DownstreamChannels []DownstreamChannel

func (self *DownstreamChannels) UnmarshalHTML(node html.Node) error {
	return nil // TODO
}

type UpstreamChannel struct {
	Channel
	USType string // TODO custom type
	SymbolRate uint
}

func (self *UpstreamChannel) UnmarshalHTML(node html.Node) error {
	return nil // TODO
}

type UpstreamChannels []UpstreamChannel

func (self *UpstreamChannels) UnmarshalHTML(node html.Node) error {
	return nil // TODO
}
