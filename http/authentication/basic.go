package authentication

import (
	"time"

	"github.com/beaconsoftwarellc/gadget/v2/crypto"
	"github.com/beaconsoftwarellc/gadget/v2/stringutil"
	"github.com/beaconsoftwarellc/quimby/v2/http"
)

const (
	Anonymous = "anonymous"
	Basic     = "Basic"
)

// GetHashAndSalt for a specified user identity string. Boolean indicates whether the retrieval was successful
type GetHashAndSalt func(user string) (hash string, salt string, ok bool)

// NewBasic authenticator for doing basic authentication against a http context. Expects the username and password
// to be Base64 encoded separated by a ':'. Usernames must not contain a colon however password's can.
// The information should be included in the 'Authorization' header in the following format:
// Authorization: Basic QWxhZGRpbjpPcGVuU2VzYW1l
// where 'QWxhZGRpbjpPcGVuU2VzYW1l' is the base64 encoded string 'Aladdin:OpenSesame'
func NewBasic[T http.ContextBase](get GetHashAndSalt, authenticationTTL time.Duration) http.Authenticator[T] {
	return &basicAuthenticator[T]{
		get: get,
		ttl: authenticationTTL,
	}
}

// NewBasicHashAndSalt creates a hash and salt for the passed password that will authenticate using the BasicAuthenticator
// in this package.
func NewBasicHashAndSalt(password string) (hash, salt string) {
	return crypto.HashAndSalt(password)
}

type basicAuthenticator[T http.ContextBase] struct {
	get GetHashAndSalt
	ttl time.Duration
}

func (s *basicAuthenticator[T]) Authenticate(context *http.Context[T]) (http.Authentication, bool) {
	basicAuthentication := &basicAuthentication{
		created: time.Now(),
		expiry:  time.Now().Add(s.ttl),
		valid:   false,
		user:    Anonymous,
	}
	var password string
	var ok bool
	basicAuthentication.user, password, ok = context.Request.BasicAuth()
	if !ok {
		return basicAuthentication, false
	}
	hash, salt, ok := s.get(basicAuthentication.user)
	if ok && stringutil.ConstantTimeComparison(hash, crypto.Hash(password, salt)) {
		basicAuthentication.valid = true
	}
	context.SetAuthentication(basicAuthentication)
	return basicAuthentication, basicAuthentication.GetValidity()
}

func (s *basicAuthenticator[T]) SetUserAuthentication(context *http.Context[T], userID string) (http.Authentication, bool) {
	context.SetAuthentication(&basicAuthentication{created: time.Now(), expiry: time.Now().Add(s.ttl), valid: true, user: userID})
	return context.GetAuthentication(), context.GetAuthentication().GetValidity()
}

type basicAuthentication struct {
	user    string
	created time.Time
	expiry  time.Time
	valid   bool
}

func (b basicAuthentication) GetKind() string {
	return Basic
}

func (b basicAuthentication) GetUserID() string {
	return b.user
}

func (b basicAuthentication) GetCreated() time.Time {
	return b.created
}

func (b basicAuthentication) GetExpiry() time.Time {
	return b.expiry
}

func (b basicAuthentication) GetValidity() bool {
	return b.valid
}
