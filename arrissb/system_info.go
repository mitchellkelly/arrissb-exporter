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
	// "Standard Specification Compliant"
	SSC string
	HardwareVersion string
	SoftwareVersion string
	MACAddress string
	SerialNumber string
	UpTime time.Duration
	RunTime time.Duration
}

type statusDuration time.Duration

func (self *statusDuration) UnmarshalText(d []byte) error {
	var durationRegex = regexp.MustCompile(`(\d+)\s+d:\s+(\d+)\s+h:\s+(\d+)\s+m`)

	var matches = durationRegex.FindStringSubmatch(string(d))
	if len(matches) == 0 {
		return fmt.Errorf("invalid text format")
	}

	var err error

	var daysInt int
	daysInt, err = strconv.Atoi(matches[1])
	if err != nil {
		return err
	}

	var hoursInt int
	hoursInt, err = strconv.Atoi(matches[2])
	if err != nil {
		return err
	}

	var minutesInt int
	minutesInt, err = strconv.Atoi(matches[3])
	if err != nil {
		return err
	}

	var days = time.Duration(daysInt) * time.Hour * 24
	var hours = time.Duration(hoursInt) * time.Hour
	var minutes = time.Duration(minutesInt) * time.Minute

	*self = statusDuration(days + hours + minutes)

	return nil
}

func (self *SystemInfo) UnmarshalHTML(node html.Node) error {
	var info SystemInfo
	var err error

	var rows = goquery.NewDocumentFromNode(&node).Find("tr")

	for _, row := range rows.Nodes {
		var fields = goquery.NewDocumentFromNode(row).Find("td")

		var title = fields.First().Text()
		var value = fields.Last().Text()

		switch title {
		case "Standard Specification Compliant":
			info.SSC = value
		case "Hardware Version":
			info.HardwareVersion = value
		case "Software Version":
			info.SoftwareVersion = value
		case "Cable Modem MAC Address":
			info.MACAddress = value
		case "Serial Number":
			info.SerialNumber = value
		case "Up Time":
			var dur statusDuration
			err = dur.UnmarshalText([]byte(value))
			if err != nil {
				return err
			}

			info.UpTime = time.Duration(dur)
		case "Product Runtime":
			var dur statusDuration
			err = dur.UnmarshalText([]byte(value))
			if err != nil {
				return err
			}

			info.RunTime = time.Duration(dur)
		}
	}

	*self = info

	return nil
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

	var selection = doc.Find(".simpleTable > tbody")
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
