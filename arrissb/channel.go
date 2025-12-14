package arrissb

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	htmlencode "github.com/mitchellkelly/arrissb-exporter/html"
	"golang.org/x/net/html"
)

type Channel struct {
	Id uint
	Number uint
	Locked bool
	Frequency int // x100 to avoid decimals
	Power int // x100 to avoid decimals
}

func (self *Channel) UnmarshalHTML(node html.Node) error {
	var doc = goquery.NewDocumentFromNode(&node).Children()

	var idString = doc.Slice(0, 1).Text()
	var id, err = strconv.ParseUint(idString, 10, 64)
	if err != nil {
		return err
	}

	var channelNumberString = doc.Slice(2, 3).Text()
	var channelNumber uint64
	channelNumber, err = strconv.ParseUint(channelNumberString, 10, 64)

	var lockedString = doc.Slice(1, 2).Text()
	lockedString = strings.TrimSpace(lockedString)

	var frequencyString = doc.Slice(3, 4).Text()
	frequencyString = strings.Replace(frequencyString, " MHz", "", 1)

	var frequency float64
	frequency, err = strconv.ParseFloat(frequencyString, 32)
	if err != nil {
		return err
	}

	var powerString = doc.Slice(4, 5).Text()
	powerString = strings.Replace(powerString, " dBmV", "", 1)

	var power float64
	power, err = strconv.ParseFloat(powerString, 32)
	if err != nil {
		return err
	}

	*self = Channel{
		Id: uint(id),
		Number: uint(channelNumber),
		Locked: lockedString == "Locked",
		Frequency: int(frequency * 100),
		Power: int(power * 100),
	}

	return nil
}

type ModulationType string

type DownstreamChannel struct {
	Channel
	Modulation ModulationType
	SNR int // x100 to avoid decimals
	Corrected uint
	Uncorrected uint
}

func (self *DownstreamChannel) UnmarshalHTML(node html.Node) error {
	var children = slices.Collect(node.ChildNodes())

	if len(children) != 9 {
		return errors.New("incorrect node count")
	}

	var channelChildren = append(children[0 : 2], children[3 : 6]...)

	var parent = htmlencode.NewParent(channelChildren)

	var channel Channel
	var err = channel.UnmarshalHTML(parent)
	if err != nil {
		return err
	}

	var doc = goquery.NewDocumentFromNode(&node).Children()

	var modulationString = doc.Slice(2, 3).Text()

	var snrString = doc.Slice(6, 7).Text()
	snrString = strings.Replace(snrString, " dB", "", 1)

	var snr float64
	snr, err = strconv.ParseFloat(snrString, 32)
	if err != nil {
		return err
	}

	var correctedString = doc.Slice(7, 8).Text()

	var corrected uint64
	corrected, err = strconv.ParseUint(correctedString, 10, 64)

	var uncorrectedString = doc.Slice(8, 9).Text()

	var uncorrected uint64
	uncorrected, err = strconv.ParseUint(uncorrectedString, 10, 64)

	*self = DownstreamChannel{
		Channel: channel,
		Modulation: ModulationType(modulationString),
		SNR: int(snr * 100),
		Corrected: uint(corrected),
		Uncorrected: uint(uncorrected),
	}

	return nil
}

type downstreamChannels []DownstreamChannel

func (self *downstreamChannels) UnmarshalHTML(node html.Node) error {
	var rows = goquery.NewDocumentFromNode(&node).Find("tr:not(:has(strong))")

	var channels = make([]DownstreamChannel, len(rows.Nodes))

	for i, row := range rows.Nodes {
		var channel DownstreamChannel

		var err = channel.UnmarshalHTML(*row)
		if err != nil {
			return err
		}

		channels[i] = channel
	}

	*self = channels

	return nil
}

type UpstreamChannelType string

type UpstreamChannel struct {
	Channel
	USType UpstreamChannelType
	SymbolRate uint
}

func (self *UpstreamChannel) UnmarshalHTML(node html.Node) error {
	var children = slices.Collect(node.ChildNodes())

	if len(children) < 7 {
		return errors.New("incorrect node count")
	}

	var channelChildren = append(children[0 : 2], children[3 : 4]...)
	channelChildren = append(channelChildren, children[5:]...)

	var parent = htmlencode.NewParent(channelChildren)

	var channel Channel
	var err = channel.UnmarshalHTML(parent)
	if err != nil {
		return err
	}

	var doc = goquery.NewDocumentFromNode(&node).Children()

	var usType = doc.Slice(2, 3).Text()
	usType = strings.TrimSpace(usType)

	var symbolRateString = doc.Slice(4, 5).Text()
	symbolRateString = strings.Replace(symbolRateString, " kSym/s", "", 1)

	var symbolRate uint64
	symbolRate, err = strconv.ParseUint(symbolRateString, 10, 64)
	if err != nil {
		return err
	}

	*self = UpstreamChannel{
		Channel: channel,
		USType: UpstreamChannelType(usType),
		SymbolRate: uint(symbolRate),
	}

	return nil
}

type upstreamChannels []UpstreamChannel

func (self *upstreamChannels) UnmarshalHTML(node html.Node) error {
	var rows = goquery.NewDocumentFromNode(&node).Find("tr:not(:has(strong))")

	var channels = make([]UpstreamChannel, len(rows.Nodes))

	for i, row := range rows.Nodes {
		var channel UpstreamChannel

		var err = channel.UnmarshalHTML(*row)
		if err != nil {
			return err
		}

		channels[i] = channel
	}

	*self = channels

	return nil
}
