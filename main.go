package main

import (
	"fmt"

	clt "github.com/mitchellkelly/arrissb/client"
)

func main() {
	var username = "admin"
	var password = "hurling7-transpose-detached"

	var client, err = clt.NewClient(username, password)
	if err != nil {
		panic(err)
	}

	channels, err := client.GetDownstreamChannels()
	if err != nil {
		panic(err)
	}

	fmt.Println(channels, err)
}
