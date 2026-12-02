package main

import (
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/mitchellkelly/arrissb-exporter/arrissb"
	"github.com/mitchellkelly/arrissb-exporter/collector"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type ServiceConfig struct {
	Username string
	Password string
	ModemURL string
	Port Port
	UseInsecureTLS bool
}

type Port uint16

func (self Port) MarshalText() ([]byte, error) {
	return []byte(fmt.Sprintf("%d", self)), nil
}

func (self *Port) UnmarshalText(d []byte) error {
	var port64, err = strconv.ParseUint(string(d), 10, 16)
	if err != nil {
		return err
	}

	*self = Port(port64)

	return nil
}

func main() {
	var config ServiceConfig

	config.Username = os.Getenv("SB_USERNAME")
	config.Password = os.Getenv("SB_PASSWORD")
	config.ModemURL = os.Getenv("SB_MODEM_URL")
	var portString = os.Getenv("SB_SERVICE_PORT")
	_, config.UseInsecureTLS = os.LookupEnv("SB_USE_INSECURE_TLS")

	var err error
	if len(portString) != 0 {
		err = config.Port.UnmarshalText([]byte(portString))
		if err != nil {
			panic(err)
		}
	} else {
		config.Port = 9100
	}

	flag.StringVar(&config.Username, "username", config.Username, "Username for the ArrisSB user interface")
	flag.StringVar(&config.Password, "password", config.Password, "Password for the ArrisSB user interface")
	flag.StringVar(&config.ModemURL, "url", config.ModemURL, "URL of the ArrisSB user interface")
	flag.TextVar(&config.Port, "port", config.Port, "Port to run the service on")
	flag.BoolVar(&config.UseInsecureTLS, "use-insecure-tls", config.UseInsecureTLS, "Allow insecure tls access to the user interface")

	flag.Parse()

	var httpClient = http.Client{
		Timeout: time.Second * 30,
	}
	if config.UseInsecureTLS {
		var transport = http.DefaultTransport.(*http.Transport).Clone()
		transport.TLSClientConfig = &tls.Config{
			InsecureSkipVerify: true,
		}
		httpClient.Transport = transport
	}

	var opts = []arrissb.ClientOpt{arrissb.ClientWithHTTPClient(&httpClient)}
	if len(config.ModemURL) != 0 {
		opts = append(opts, arrissb.ClientWithBaseURL(config.ModemURL))
	}

	var client = arrissb.NewClient(config.Username, config.Password, opts...)

	var collector = collector.NewCollector(client)
	prometheus.MustRegister(collector)

	var mux = http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())

	var server = http.Server{
		Addr: fmt.Sprintf(":%d", config.Port),
		Handler: mux,
	}

	log.Println("Starting service")

	go func() {
		var e = server.ListenAndServe()
		if e != nil && errors.Is(e, http.ErrServerClosed) == false {
			log.Fatalf("error while serving: %s\n", e)
		}
	}()

	var stop = make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("Stopping service")

	err = server.Close()
	if err != nil {
		log.Fatalf("error while closing: %s\n", err)
	}
}
