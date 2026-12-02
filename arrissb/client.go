package arrissb

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"golang.org/x/oauth2"
)

const userAgent = "ArrisSB-Client"
const DefaultUrl = "http://192.168.100.1"

type Client struct {
	BaseURL string
	HTTPClient *http.Client
}

type ClientOpt func(*Client)

func ClientWithHTTPClient(httpClient *http.Client) ClientOpt {
	return func(c *Client) {
		c.HTTPClient = httpClient
	}
}

func ClientWithBaseURL(baseURL string) ClientOpt {
	return func(c *Client) {
		c.BaseURL = baseURL
	}
}

func NewClient(username string, password string, opts ...ClientOpt) Client {
	var client = Client{
		HTTPClient: &http.Client{
			Timeout: time.Second * 30,
		},
		BaseURL: DefaultUrl,
	}

	for _, opt := range opts {
		opt(&client)
	}

	var tokenSource = NewCookieTokenSource(
		username,
		password,
		CTSWithHTTPClient(client.HTTPClient),
		CTSWithBaseURL(client.BaseURL),
	)

	var ctx = context.WithValue(context.Background(), oauth2.HTTPClient, client.HTTPClient)
	var httpClient = oauth2.NewClient(ctx, tokenSource)
	// set up the round tripper so the oauth round tripper is called first
	// and then ours is called and then the default is called
	var tripper = httpClient.Transport.(*oauth2.Transport).Base
	httpClient.Transport.(*oauth2.Transport).Base = &cookieSwapTransport{
		Base: tripper,
	}

	client.HTTPClient = httpClient

	return client
}

func (self Client) NewRequest(ctx context.Context, endpoint string) (*http.Request, error) {
	var urlString = self.BaseURL

	var requestUrl = fmt.Sprintf("%s%s", urlString, endpoint)

    return http.NewRequestWithContext(ctx, http.MethodGet, requestUrl, nil)
}

func (self Client) Do(request *http.Request) (*http.Response, error) {
	// set the request user agent header
	request.Header.Set("User-Agent", userAgent)
	// dont allow request caching so that we always get the most up to date data
	request.Header.Set("Cache-Control", "no-cache")

	var response, err = self.HTTPClient.Do(request)
	if err != nil {
		return nil, err
	}

	if err = CheckResponse(response); err != nil {
		// Callers only receive a response when the request was successful, so
		// the body must be drained and closed here. Otherwise every non-2xx
		// response leaks a connection and its buffers.
		_, _ = io.Copy(io.Discard, response.Body)
		response.Body.Close()

		return nil, err
	}

	return response, nil
}

func CheckResponse(response *http.Response) error {
	var err error

	if (response.StatusCode < 200 || 300 <= response.StatusCode){
	    err = fmt.Errorf("error unexpected status code: %d", response.StatusCode)
	}

	return err
}
