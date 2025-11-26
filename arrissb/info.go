package arrissb

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/PuerkitoBio/goquery"
	htmlencode "github.com/mitchellkelly/arrissb-exporter/html"
	"golang.org/x/net/html"
)

type Info struct {
	SSC string // "Standard Specification Compliant"
	HardwareVersion string
	SoftwareVersion string
	MACAddress string
	SerialNumber string
	UpTime time.Duration // 1 d: 22 h: 24 m
}

func (self *Info) UnmarshalHTML(node html.Node) error {
	return nil // TODO
}

func (self Client) GetProductInfo(ctx context.Context) (Info, error) {
	var endpoint = "/cgi-bin/swinfo"

	var request, err = self.NewRequest(ctx, endpoint)
	if err != nil {
		return Info{}, err
	}

	var response *http.Response
	response, err = self.Do(request)
	if err != nil {
		return Info{}, err
	}
	defer response.Body.Close()

	var doc *goquery.Document
	doc, err = goquery.NewDocumentFromReader(response.Body)
	if err != nil {
		return Info{}, err
	}

	var selection = doc.Find(".TODO")
	if len(selection.Nodes) == 0 {
		return Info{}, fmt.Errorf("error parsing page: no info table")
	}

	var parent = htmlencode.NewParent(selection.Nodes)

	var info Info
	err = info.UnmarshalHTML(parent)
	if err != nil {
		return Info{}, err
	}

	return info, nil
}
