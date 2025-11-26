package main

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"time"

	clt "github.com/mitchellkelly/arrissb/client"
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

	var client, err = clt.NewClient(username, password, clt.ClientWithHTTPClient(&httpClient))
	if err != nil {
		panic(err) // TODO handle gracefully
	}

	var info clt.Info
	info, err = client.GetProductInfo()
	if err != nil {
		panic(err) // TODO handle gracefully
	}

	var status clt.Status
	status, err = client.GetStatus()
	if err != nil {
		panic(err) // TODO handle gracefully
	}

	var events []clt.Event
	events, err = client.GetEvents()
	if err != nil {
		panic(err) // TODO handle gracefully
	}


	// TODO time to retrieve info and other system metrics
	// TODO go server exposing /metrics

	fmt.Printf("%+v\n, %s", status, err)
}
