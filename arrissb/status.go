package arrissb

import (
	"context"
	"fmt"
	"net/http"

	"github.com/PuerkitoBio/goquery"
	htmlencode "github.com/mitchellkelly/arrissb-exporter/html"
	"golang.org/x/net/html"
)

type StartupStatus struct {
	AquiredDownstreamChannel bool
	ConnectivityOk bool
	BootOk bool
	ConfigFileOk bool
	SecurityEnabled bool
	NetworkAccessEnabled bool
}

type statusField struct {
	Description string
	Status string
	Comment string
}

func (self *statusField) UnmarshalHTML(node html.Node) error {
	// fmt.Println("statusField")
	// html.Render(os.Stdout, &node)
	// fmt.Println() // TODO

	var children = htmlencode.Children(node)
	var dataCounter uint8 = 0
	for _, x := range children {
		if x.FirstChild == nil {
			continue
		}

		switch dataCounter {
		case 0:
			self.Description = x.FirstChild.Data
		case 1:
			self.Status = x.FirstChild.Data
		case 2:
			self.Comment = x.FirstChild.Data
		}

		dataCounter = dataCounter + 1
	}

	return nil
}

func (self *StartupStatus) UnmarshalHTML(node html.Node) error {
	var err error

	var rows = htmlencode.Children(node)
	for _, x := range rows {
		var field statusField
		err = field.UnmarshalHTML(*x)
		if err != nil {
			return err
		}

		fmt.Printf("%+v\n", field) // TODO remove

		switch field.Description {
		case "Acquire Downstream Channel":
			self.AquiredDownstreamChannel = field.Comment == "Locked"
		case "Connectivity State":
			self.ConnectivityOk = field.Status == "OK"
		case "Boot State":
			self.BootOk = field.Status == "OK"
		case "Configuration File":
			self.ConfigFileOk = field.Status == "OK"
		case "Security":
			self.SecurityEnabled = field.Status == "Enabled"
		case "DOCSIS Network Access Enabled":
			self.NetworkAccessEnabled = field.Status == "Allowed"
		}
	}

	return err
}

type Status struct {
	StartupStatus StartupStatus
	DownstreamChannels []DownstreamChannel
	UpstreamChannels []UpstreamChannel
}

func (self *Status) UnmarshalHTML(node html.Node) error {
	var errFmt = "error unmarshaling status: %w"

	var children = htmlencode.Children(node)

	var err error
	if len(children) > 0 {
		err = self.StartupStatus.UnmarshalHTML(*children[0])
		if err != nil {
			return fmt.Errorf(errFmt, err)
		}
	}

	var siblings []*html.Node
	if len(children) > 1 {
		siblings = htmlencode.Siblings(*children[1])
		self.DownstreamChannels, err = htmlencode.Unmarshal[DownstreamChannel](siblings)
		if err != nil {
			return fmt.Errorf(errFmt, err)
		}
	}

	if len(children) > 2 {
		siblings = htmlencode.Siblings(*children[2])
		self.UpstreamChannels, err = htmlencode.Unmarshal[UpstreamChannel](siblings)
		if err != nil {
			return fmt.Errorf(errFmt, err)
		}
	}

	return nil
}

func (self Client) GetStatus(ctx context.Context) (Status, error) {
	var endpoint = "/cgi-bin/status"

	var request, err = self.NewRequest(ctx, endpoint)
	if err != nil {
		return Status{}, err
	}

	var response *http.Response
	response, err = self.Do(request)
	if err != nil {
		return Status{}, err
	}
	defer response.Body.Close()

	var doc *goquery.Document
	doc, err = goquery.NewDocumentFromReader(response.Body)
	if err != nil {
		return Status{}, err
	}

	var selection = doc.Find(".simpleTable tbody")
	if len(selection.Nodes) == 0 {
		return Status{}, fmt.Errorf("error parsing page: no status table")
	}

	var parent = htmlencode.NewParent(selection.Nodes)

	var status Status
	err = status.UnmarshalHTML(parent)
	if err != nil {
		return Status{}, err
	}

	return status, nil
}
