package arrissb

import (
	"golang.org/x/net/html"
)

type LockStatus uint
const (
	LockStatusUnknown LockStatus = 0
	LockStatusLocked LockStatus = 1
	LockStatusUnlocked LockStatus = 2
)

var lockedStatusesStrings = map[LockStatus]string{
	LockStatusUnknown: "unknown",
	LockStatusLocked: "locked",
	LockStatusUnlocked: "unlocked",
}

func (self LockStatus) MarshalText() ([]byte, error) {
	var statusText, haveStatusText = lockedStatusesStrings[self]
	if !haveStatusText {
		statusText, _ = lockedStatusesStrings[LockStatusUnknown]
	}

	return []byte(statusText), nil
}

func (self *LockStatus) UnmarshalText(d []byte) error {
	var expectedStatus = string(d)

	var newStatus = LockStatusUnknown
	for k, val := range lockedStatusesStrings {
		if expectedStatus == val {
			newStatus = k
		}
	}

	*self = newStatus

	return nil
}

type Channel struct {
	ID uint
	Number uint
	LockStatus LockStatus
	Frequency uint // x100 to avoid decimals
	Power uint // x100 to avoid decimals
}

func (self *Channel) UnmarshalHTML(node html.Node) error {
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
