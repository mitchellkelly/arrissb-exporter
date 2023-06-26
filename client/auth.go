package client

import (
	"bytes"
	"crypto/tls"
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
	BaseUrl string
}

func (self CookieTokenSource) Token() (*oauth2.Token, error) {
	var token *oauth2.Token

	var jar, _ = cookiejar.New(&cookiejar.Options{
		PublicSuffixList: publicsuffix.List,
	})
	// TODO make a sb client so the user-agent gets set?
	var httpClient = http.Client{
		Jar: jar,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
		},
	}

	// parse the base url so we can use it to get / set cookies
	var baseUrl, _ = url.Parse(self.BaseUrl + "/cgi-bin/")

	// nonce needs to be a 6 digit number
	// so we create a number in the range [0,900000) and add 100000
	var nonce = rand.Int31n(900000) + 100000
	var nonceString = fmt.Sprintf("%d", nonce)

	var nonceCookie = http.Cookie{
		Name: "ar_nonce",
		Value: nonceString,
	}
	// add the nonce cookie to the cookie jar
	httpClient.Jar.SetCookies(baseUrl, []*http.Cookie{&nonceCookie})

	var requestUrl = fmt.Sprintf("%s/cgi-bin/adv_pwd_cgi", self.BaseUrl)
	var requestBody = encodedAuthBody(self.Username, self.Password, nonceString)
	var request, _ = http.NewRequest(http.MethodPost, requestUrl, requestBody)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var _, err = httpClient.Do(request)
	if err == nil {
		var sessionCookie *http.Cookie

		// find the session token in the cookie list
		for _, c := range httpClient.Jar.Cookies(baseUrl) {
			if c.Name == sessionCookieName {
				sessionCookie = c
			}
		}

		if sessionCookie != nil {
			// set the token values using the cookie data
			token = &oauth2.Token{
				AccessToken: sessionCookie.Value,
				TokenType: sessionCookie.Name,
				// TODO set to an appropriate time
				Expiry: time.Now().Add(time.Hour), // expire in a hour // TODO might not need to refresh this often.. if ever
			}
		} else {
			err = fmt.Errorf("An error occured logging in to the website: a session token was not returned")
		}
	}

	return token, err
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
