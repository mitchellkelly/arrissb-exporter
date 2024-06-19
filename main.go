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

	var status clt.Status
	status, err = client.GetStatus()
	if err != nil {
		panic(err)
	}

	fmt.Printf("%+v\n, %s", status, err)
}
