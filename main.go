package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"time"

	"github.com/mitchellkelly/arrissb-exporter/arrissb"
)

func main() {
	var username = "admin"
	var password = "hurling7-transpose-detached"

	var httpClient = http.Client{
		Timeout: time.Second * 30,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
		},
	}

	var client, err = arrissb.NewClient(username, password, arrissb.ClientWithHTTPClient(&httpClient))
	if err != nil {
		panic(err) // TODO handle gracefully
	}

	var ctx = context.TODO()

	var info arrissb.Info
	info, err = client.GetProductInfo(ctx)
	if err != nil {
		panic(err) // TODO handle gracefully
	}

	var status arrissb.Status
	status, err = client.GetStatus(ctx)
	if err != nil {
		panic(err) // TODO handle gracefully
	}

	var events []arrissb.Event
	events, err = client.GetEvents(ctx)
	if err != nil {
		panic(err) // TODO handle gracefully
	}

	// TODO calc time it takes to retrieve info
	// TODO other system/exporter metrics
	// TODO go server exposing /metrics

	fmt.Printf("%+v\n, %s", info, err)
	fmt.Printf("%+v\n, %s", status, err)
	fmt.Printf("%+v\n, %s", events, err)
}
