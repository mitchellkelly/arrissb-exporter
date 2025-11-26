package arrissb

import (
	"net/http"
)

// transport to swap 'Authorization: <name> <value>' to a cookie like <name>: <value>
type cookieSwapTransport struct {
	Base http.RoundTripper
}

func (self cookieSwapTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	var req2 = cloneRequest(request) // per RoundTripper contract

	var sessionCookieValue string
	// move the session token from the authorization header to a cookie on the http client
	var sessionString = req2.Header.Get("Authorization")

	// the session string is in the format "<session_cookie_name> <session_cookie>"
	if len(sessionString) > len(sessionCookieName) + 1 {
		sessionCookieValue = sessionString[len(sessionCookieName) + 1:]
	}

	if len(sessionCookieValue) != 0 {
		// remove the authorization header
		req2.Header.Del("Authorization")

		var sessionCookie = http.Cookie{
			Name: sessionCookieName,
			Value: sessionCookieValue,
		}

		// set the session cookie on the request
		req2.AddCookie(&sessionCookie)
	}

	return self.base().RoundTrip(req2)
}

// NOTE: taken mostly from https://github.com/golang/oauth2/blob/bf48bf16ab8d622ce64ec6ce98d2c98f916b6303/transport.go#L70
func (self cookieSwapTransport) base() http.RoundTripper {
	var base = self.Base

	if self.Base == nil {
		base = http.DefaultTransport
	}

	return base
}

// NOTE: taken from https://github.com/golang/oauth2/blob/bf48bf16ab8d622ce64ec6ce98d2c98f916b6303/transport.go#L79
// cloneRequest returns a clone of the provided *http.Request.
// The clone is a shallow copy of the struct and its Header map.
func cloneRequest(r *http.Request) *http.Request {
	// shallow copy of the struct
	r2 := new(http.Request)
	*r2 = *r
	// deep copy of the Header
	r2.Header = make(http.Header, len(r.Header))
	for k, s := range r.Header {
		r2.Header[k] = append([]string(nil), s...)
	}
	return r2
}
