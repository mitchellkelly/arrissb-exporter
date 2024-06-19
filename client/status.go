package client

import (
	"golang.org/x/net/html"
)

type StartupStatus struct {
	AquiredDownstreamChannel bool
	ConnectivityOK bool
	BootOK bool
	ConfigFileOK bool
	SecurityEnabled bool
	NetworkAccessEnabled bool
}

type statusField struct {
	Description string
	Status string
	Comment string
}

func (self *statusField) UnmarshalHTML(node html.Node) error {
	return nil // TODO
}

func (self *StartupStatus) UnmarshalHTML(node html.Node) error {
	return nil // TODO
}

type Status struct {
	StartupStatus StartupStatus
	DownstreamChannels DownstreamChannels
	UpstreamChannels UpstreamChannels
}

func (self *Status) UnmarshalHTML(node html.Node) error {
	return nil // TODO
}

func (self Client) GetStatus() (Status, error) {
	var status Status

	return status, nil // TODO
}
