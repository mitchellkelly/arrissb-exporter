package arrissb

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/PuerkitoBio/goquery"
	htmlencode "github.com/mitchellkelly/arrissb-exporter/html"
	"golang.org/x/net/html"
)

type SystemInfo struct {
	SSC string // "Standard Specification Compliant"
	HardwareVersion string
	SoftwareVersion string
	MACAddress string
	SerialNumber string
	UpTime time.Duration
}

func (self *SystemInfo) UnmarshalHTML(node html.Node) error {
	var uptimeText = "" // TODO get from element
	var uptime time.Duration

	var uptimeRegex = regexp.MustCompile(`(\d+) d: (\d+) h: (\d+) m`)
	var matches = uptimeRegex.FindStringSubmatch(uptimeText)
	if len(matches) != 0 {
		var days, _ = strconv.Atoi(matches[1])
		var hours, _ = strconv.Atoi(matches[2])
		var minutes, _ = strconv.Atoi(matches[3])

		uptime = time.Duration(days) * time.Hour * 24 + time.Duration(hours) * time.Hour + time.Duration(minutes) * time.Minute
	}

	self.UpTime = uptime

	return nil // TODO
}

func (self Client) GetSystemInfo(ctx context.Context) (SystemInfo, error) {
	var endpoint = "/cgi-bin/swinfo"

	var request, err = self.NewRequest(ctx, endpoint)
	if err != nil {
		return SystemInfo{}, err
	}

	var response *http.Response
	response, err = self.Do(request)
	if err != nil {
		return SystemInfo{}, err
	}
	defer response.Body.Close()

	var doc *goquery.Document
	doc, err = goquery.NewDocumentFromReader(response.Body)
	if err != nil {
		return SystemInfo{}, err
	}

	var selection = doc.Find(".TODO")
	if len(selection.Nodes) == 0 {
		return SystemInfo{}, fmt.Errorf("error parsing page: no info table")
	}

	var parent = htmlencode.NewParent(selection.Nodes)

	var info SystemInfo
	err = info.UnmarshalHTML(parent)
	if err != nil {
		return SystemInfo{}, err
	}

	return info, nil
}
