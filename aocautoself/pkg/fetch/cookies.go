package fetch

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"time"

	"github.com/browserutils/kooky"

	_ "github.com/browserutils/kooky/browser/firefox"
)

const (
	cookieDomain = "adventofcode.com"
	cookieName   = "session"
)

// FirefoxCookie reads the adventofcode.com session cookie from the local install of Firefox.
func FirefoxCookie() (*http.Cookie, error) {
	session := ""

	cookieSeq := kooky.TraverseCookies(
		context.TODO(),
		kooky.ExpiresAfter(time.Now()),
		kooky.DomainHasSuffix(cookieDomain),
		kooky.Name(cookieName),
	).OnlyCookies()

	for cookie, err := range cookieSeq {
		if err != nil {
			return nil, fmt.Errorf("reading cookies: %w", err)
		}

		session = cookie.Value

		break
	}

	if session == "" {
		return nil, fmt.Errorf("could not find '%s' cookie from '%s' domain in default profile of Firefox cookie store",
			cookieName, cookieDomain)
	}

	if !regexp.MustCompile(`(?i)^[0-9a-f]{128}$`).MatchString(session) {
		return nil, fmt.Errorf("session cookie '%s' was not a 128 character hexadecimal", session)
	}

	cookie := &http.Cookie{
		Name:  cookieName,
		Value: session,
	}

	return cookie, nil
}
