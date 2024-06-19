package client

import (
	"context"
	"crypto/tls"
	"fmt"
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
	var tokenSource = CookieTokenSource{
		Username: username,
		Password: password,
		BaseUrl: DefaultUrl,
	}
	var _, err = tokenSource.Token()
	if err != nil {
		return Client{}, err
	}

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

	return Client{
		HttpClient: *httpClient,
		BaseUrl: DefaultUrl,
	}, nil
}

func (self Client) NewRequest(endpoint string) (*http.Request, error) {
	var urlString = self.BaseUrl

	// append '/' between the base url and the endpoint if there isnt one already
	// or remove '/' if there is one on both the base url and the endpoint
	if len(endpoint) > 0 && len(urlString) > 0 {
		var urlHasSlashPrefix = urlString[len(urlString) - 1] == '/'
		var endpointHasSlashSuffix = endpoint[0] == '/'

		if urlHasSlashPrefix == false && endpointHasSlashSuffix == false {
			// prepend a '/' to the endpoint if neither the base url or the endpoint have one
			endpoint = fmt.Sprintf("/%s", endpoint)
		} else if urlHasSlashPrefix && endpointHasSlashSuffix {
			// strip '/' from the base url if both the url and the endpoint have one
			urlString = urlString[0:len(urlString) - 1]
		}
	}

	var requestUrl = fmt.Sprintf("%s%s", urlString, endpoint)

    return http.NewRequest(http.MethodGet, requestUrl, nil)
}

func (self Client) Do(request *http.Request) (*http.Response, error) {
	// set the request user agent header
	request.Header.Set("User-Agent", userAgent)
	// dont allow request caching
	request.Header.Set("Cache-Control", "no-cache") // TODO why?

	var response, err = self.HttpClient.Do(request)
	if err == nil && response != nil {
		err = CheckResponse(response)
	}

	return response, err
}

func CheckResponse(response *http.Response) error {
	var err error

	// if response has a non 200 status
	if (response.StatusCode < 200 || 300 <= response.StatusCode){
	    err = fmt.Errorf("An unexpected status code was returned: %d", response.StatusCode)
	}

	return err
}
