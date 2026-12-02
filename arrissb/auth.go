package arrissb

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"time"

	"golang.org/x/net/publicsuffix"
	"golang.org/x/oauth2"
)

// name of the session cookie the webpage uses
const sessionCookieName = "credential"

// token source that uses username / password to log in and get a cookie
type CookieTokenSource struct {
	Username string
	Password string
	BaseURL string
	HTTPClient *http.Client
}

type CookieTokenSourceOpt func(*CookieTokenSource)

func CTSWithHTTPClient(httpClient *http.Client) CookieTokenSourceOpt {
	return func(cts *CookieTokenSource) {
		cts.HTTPClient = httpClient
	}
}

func CTSWithBaseURL(baseURL string) CookieTokenSourceOpt {
	return func(cts *CookieTokenSource) {
		cts.BaseURL = baseURL
	}
}

func NewCookieTokenSource(username string, password string, opts ...CookieTokenSourceOpt) CookieTokenSource {
	var tokenSource = CookieTokenSource{
		Username: username,
		Password: password,
		BaseURL: DefaultUrl,
		HTTPClient: &http.Client{
			Timeout: time.Second * 10,
		},
	}

	for _, opt := range opts {
		opt(&tokenSource)
	}

	return tokenSource
}

func (self CookieTokenSource) Token() (*oauth2.Token, error) {
	if self.HTTPClient.Jar == nil {
		var jar, _ = cookiejar.New(&cookiejar.Options{
			PublicSuffixList: publicsuffix.List,
		}) // TODO do we need the public suffix list?

		self.HTTPClient.Jar = jar // TODO make sure this doesnt change the jar outside of this function
	}

	// parse the base url so we can use it to get & set cookies
	var baseUrl, err = url.Parse(self.BaseURL + "/cgi-bin/") // TODO figure this out when we create the TS
	if err != nil {
		return nil, err
	}

	var requestUrl = fmt.Sprintf("%s/cgi-bin/adv_pwd_cgi", self.BaseURL)

	// nonce needs to be a 6 digit number
	// so we create a number in the range [0,900000) and add 100000
	var nonce = rand.Int31n(900000) + 100000
	var nonceString = fmt.Sprintf("%d", nonce)

	var requestBody = encodedAuthBody(self.Username, self.Password, nonceString)

	var request *http.Request
	request, err = http.NewRequest(http.MethodPost, requestUrl, requestBody)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var response *http.Response
	response, err = self.HTTPClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, response.Body)

	if err = CheckResponse(response); err != nil {
		return nil, fmt.Errorf("error logging in: %w", err)
	}

	var sessionCookie *http.Cookie
	// find the session token in the cookie list
	for _, c := range self.HTTPClient.Jar.Cookies(baseUrl) {
		if c.Name == sessionCookieName {
			sessionCookie = c
		}
	}
	if sessionCookie == nil {
		return nil, fmt.Errorf("error logging in: session token not returned")
	}

	// use the cookie data to create a token
	return &oauth2.Token{
		AccessToken: sessionCookie.Value,
		TokenType: sessionCookie.Name,
		// TODO make sure the cookie expiration works as expected
		Expiry: sessionCookie.Expires,
	}, nil
}

// create a form-url-encoded body from the username, password
// we cant just use url.Values.Encode() because the server expects the values in a certain order
func encodedAuthBody(username string, password string, nonce string) io.Reader {
	var creds = fmt.Sprintf("username=%s:password=%s", username, password)

	var buffer = bytes.NewBuffer(nil)
	buffer.WriteString("arguments=")

	// base64 encode the credentials and add them to the buffer
	var _, err = base64.NewEncoder(base64.StdEncoding, buffer).Write([]byte(creds))
	if err != nil {
		panic(err) // TODO
	}

	buffer.WriteByte('&')
	buffer.WriteString(fmt.Sprintf("ar_nonce=%s", nonce))

	return buffer
}
