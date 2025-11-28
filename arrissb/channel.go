package arrissb

import (
	"golang.org/x/net/html"
)

type Channel struct {
	Id uint
	Number uint
	Locked bool
	Frequency uint // x100 to avoid decimals
	Power uint // x100 to avoid decimals
}

func (self *Channel) UnmarshalHTML(node html.Node) error {
	// TODO "Locked" comes from a status: "locked" | "unlocked"

	return nil // TODO
}

type ModulationType string

type DownstreamChannel struct {
	Channel
	Modulation ModulationType
	SNR uint // x100 to avoid decimals
	Corrected uint
	Uncorrected uint
}

func (self *DownstreamChannel) UnmarshalHTML(node html.Node) error {
	return nil // TODO
}

type UpstreamChannelType string

type UpstreamChannel struct {
	Channel
	USType UpstreamChannelType
	SymbolRate uint
}

func (self *UpstreamChannel) UnmarshalHTML(node html.Node) error {
	return nil // TODO
}
