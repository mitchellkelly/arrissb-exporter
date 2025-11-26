package arrissb

import (
	"fmt"
	"net/http"
	"time"

	"github.com/PuerkitoBio/goquery"
	htmlencode "github.com/mitchellkelly/arrissb-exporter/html"
	"golang.org/x/net/html"
)

type Event struct {
	Time time.Time
	Priority uint8
	Description string
}

func (self *Event) UnmarshalHTML(node html.Node) error {
	return nil // TODO
}

func (self Client) GetEvents() ([]Event, error) {
	var endpoint = "/cgi-bin/eventlog"

	var request, err = self.NewRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var response *http.Response
	response, err = self.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	var doc *goquery.Document
	doc, err = goquery.NewDocumentFromReader(response.Body)
	if err != nil {
		return nil, err
	}

	var selection = doc.Find(".TODO")
	if len(selection.Nodes) == 0 {
		return nil, fmt.Errorf("error parsing page: no event table")
	}

	var events []Event
	events, err = htmlencode.Unmarshal[Event](selection.Nodes)
	if err != nil {
		return nil, err
	}

	return events, nil
}
