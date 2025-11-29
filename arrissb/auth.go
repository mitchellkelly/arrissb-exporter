package arrissb

import (
	"bytes"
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

	if tokenSource.HTTPClient.Jar == nil {
		var jar, _ = cookiejar.New(&cookiejar.Options{
			PublicSuffixList: publicsuffix.List,
		}) // TODO do we need the public suffix list?

		tokenSource.HTTPClient.Jar = jar
	}

	return tokenSource
}

func (self CookieTokenSource) Token() (*oauth2.Token, error) {
	// TODO do we need a new jar every time?

	// parse the base url so we can use it to get & set cookies
	var baseUrl, err = url.Parse(self.BaseURL + "/cgi-bin/")
	if err != nil {
		return nil, err
	}

	// nonce needs to be a 6 digit number
	// so we create a number in the range [0,900000) and add 100000
	var nonce = rand.Int31n(900000) + 100000
	var nonceString = fmt.Sprintf("%d", nonce)

	var nonceCookie = http.Cookie{
		Name: "ar_nonce",
		Value: nonceString,
	}
	// add the nonce cookie to the cookie jar
	self.HTTPClient.Jar.SetCookies(baseUrl, []*http.Cookie{&nonceCookie})

	var requestUrl = fmt.Sprintf("%s/cgi-bin/adv_pwd_cgi", self.BaseURL)
	var requestBody = encodedAuthBody(self.Username, self.Password, nonceString)

	var request *http.Request
	request, err = http.NewRequest(http.MethodPost, requestUrl, requestBody)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	_, err = self.HTTPClient.Do(request)
	if err != nil {
		return nil, err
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

	// use the cookie data to create the token
	return &oauth2.Token{
		AccessToken: sessionCookie.Value,
		TokenType: sessionCookie.Name,
		// TODO set to an appropriate time
		Expiry: time.Now().Add(time.Hour), // expire in a hour // TODO might not need to refresh this often.. if ever
	}, nil
}

// create a form-url-encoded body from the username, password, nonce
// we cant just use url.Values.Encode() because the server expects the values in a certain order
func encodedAuthBody(username, password, nonce string) io.Reader {
	var usernamePair = fmt.Sprintf("username=%s", url.QueryEscape(username))
	var passowrdPair = fmt.Sprintf("password=%s", url.QueryEscape(password))
	var noncePair = fmt.Sprintf("ar_nonce=%s", url.QueryEscape(nonce))

	var buffer = bytes.NewBuffer([]byte{})
	buffer.Write([]byte(usernamePair))
	buffer.WriteByte('&')
	buffer.Write([]byte(passowrdPair))
	buffer.WriteByte('&')
	buffer.Write([]byte(noncePair))

	return buffer
}
