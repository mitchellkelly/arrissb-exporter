package client

import (
	"context"
	"crypto/tls"
	"net/http"

	"golang.org/x/oauth2"
)

const userAgent = "MK-ArrisSB-Client"
const DefaultUrl = "https://192.168.100.1"

type Client struct {
	BaseUrl string
	HttpClient http.Client
}

func NewClient(username string, password string) (Client, error) {
	var client Client
	var err error

	var tokenSource = CookieTokenSource{
		Username: username,
		Password: password,
		BaseUrl: DefaultUrl,
	}
	_, err = tokenSource.Token()

	if err == nil {
		var insecureHttpClient = &http.Client{
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: true,
				},
			},
		}
		var ctx = context.WithValue(context.Background(), oauth2.HTTPClient, insecureHttpClient)
		var httpClient = oauth2.NewClient(ctx, tokenSource)

		// set up the round tripper so the oauth round tripper is called first
		// and then ours is called and then the default is called
		var tripper = httpClient.Transport.(*oauth2.Transport).Base
		httpClient.Transport.(*oauth2.Transport).Base = &cookieSwapTransport{
			Base: tripper,
		}

		client = Client{
			HttpClient: *httpClient,
			BaseUrl: DefaultUrl,
		}
	}

	return client, err
}

func (self Client) Do(request *http.Request) (*http.Response, error) {
	var resp *http.Response
	var err error

	// set the request user agent header
	request.Header.Set("User-Agent", userAgent)
	// dont allow request caching
	request.Header.Set("Cache-Control", "no-cache") // TODO why?

	resp, err = self.HttpClient.Do(request)

	return resp, err
}
