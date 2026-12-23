package services

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// default session TTL constant
const defaultSessionTTL = 24 * time.Hour

// helper function to get session TTL
func getSessionTTL(ttlHours time.Duration) time.Duration {
	if ttlHours <= 0 {
		return defaultSessionTTL
	}
	return time.Duration(ttlHours) * time.Hour
}

// helper function to set cookie
func setCookie(c *gin.Context, name, value string, ttl time.Duration) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: name, Value: value, Path: "/",
		Expires: time.Now().Add(ttl), MaxAge: int(ttl.Seconds()),
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

// helper function to return cookie name
func tokenCookieName(user string) string { return "foxden_token_" + user }

// helper function to issue user token with specific scope
func issueUserToken(c *gin.Context, name, scope string, ttl time.Duration, verbose int) (string, error) {
	token, err := IssueUserToken(name, scope, ttl, verbose)
	if err == nil {
		setCookie(c, "user", name, getSessionTTL(ttl))
		setCookie(c, tokenCookieName(name), token, getSessionTTL(ttl))
	}
	return token, err
}

// helper function to get instance of HttpRequest object
func GetHttpRequest(c *gin.Context, user, scope string, ttl time.Duration, verbose int) (*HttpRequest, error) {
	if user == "" {
		user = "foxden"
	}
	if scope == "" {
		scope = "read"
	}
	httpRequest := NewHttpRequest(scope, verbose)
	token, err := issueUserToken(c, user, scope, getSessionTTL(ttl), verbose)
	if err == nil {
		httpRequest.Token = token
	} else {
		log.Printf("fail to issue %s token for %q: %v", scope, user, err)
	}
	return httpRequest, err
}
