package main

import (
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mitchellkelly/arrissb-exporter/arrissb"
	"github.com/mitchellkelly/arrissb-exporter/collector"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	var username = "admin"
	var password = "hurling7-transpose-detached" // TODO config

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

	// TODO configuration for changing modem address
	// TODO and for port?
	var port = 9100

	var collector = collector.NewCollector(client)
	prometheus.MustRegister(collector)

	var mux = http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())

	var server = http.Server{
		Addr: fmt.Sprintf(":%d", port),
		Handler: mux,
	}

	go func() {
		var e = server.ListenAndServe()
		if e != nil && errors.Is(e, http.ErrServerClosed) == false {
			log.Fatalf("error while serving: %s\n", e)
		}
	}()

	var stop = make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	err = server.Close()
	if err != nil {
		log.Fatalf("error while closing: %s\n", err)
	}
}
