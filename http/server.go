package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/beaconsoftwarellc/gadget/v2/log"
	"github.com/beaconsoftwarellc/gadget/v2/stringutil"
	qerror "github.com/beaconsoftwarellc/quimby/v2/errors"
)

// HealthCheckRoute is the default URI for health checks
const HealthCheckRoute = "health"
const healthCheckURI = "/" + HealthCheckRoute

// RESTServer is a struct for managing the configuration and start up of an
// http/s server using the routing and controller logic in this package.
type RESTServer[T ContextBase] struct {
	Address    string
	Port       int
	Router     Router[T]
	newContext NewContextBase[T]
}

// NewContextBase for an incoming request
type NewContextBase[T ContextBase] func(context.Context) T

// CreateRESTServer initializes a RESTServer struct and returns it.
func CreateRESTServer[T ContextBase](address string, rootController Controller[T],
	newContext NewContextBase[T]) RESTServer[T] {
	server := RESTServer[T]{Address: address}
	server.Router = CreateRouter(rootController)
	server.newContext = newContext
	return server
}

// ServeHTTP processes the HTTP Request
func (server *RESTServer[T]) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := CreateContext(server.newContext(r.Context()), w, r, server.Router, nil)
	if !ctx.HasError() {
		switch ctx.GetMethod() {
		case http.MethodGet:
			ctx.GetRoute().Controller.Get(ctx)
		case http.MethodPost:
			ctx.GetRoute().Controller.Post(ctx)
		case http.MethodPut:
			ctx.GetRoute().Controller.Put(ctx)
		case http.MethodPatch:
			ctx.GetRoute().Controller.Patch(ctx)
		case http.MethodDelete:
			ctx.GetRoute().Controller.Delete(ctx)
		case http.MethodOptions:
			ctx.GetRoute().Controller.Options(ctx)
		default:
			ctx.SetError(qerror.NewRestError(qerror.MethodNotAllowed, "", nil),
				http.StatusMethodNotAllowed)
		}
	}
	server.CompleteRequest(start, ctx)
}

const (
	contentTypeHeader             = "Content-Type"
	contentTypeJSON               = "application/json"
	contentTypeForm               = "application/x-www-form-urlencoded"
	contentTypeMultiPartFormData  = "multipart/form-data"
	contentTypeMultiPartFormData1 = "multipart/mixed"
	locationHeader                = "Location"
	cfConnectingIPHeader          = "CF-Connecting-IP"
	xForwardedForHeader           = "X-Forwarded-For"
)

// CompleteRequest generates output and completes the Request
func (server *RESTServer[T]) CompleteRequest(start time.Time, ctx *Context[T]) {
	if healthCheckURI != ctx.URI {
		defer func(start time.Time) {
			ctx.GetLogger().Accessf("%s %s %s %s %d %dms %s %s %s",
				ctx.Request.RemoteAddr,
				ctx.Request.Method,
				ctx.Request.Proto,
				ctx.Request.URL.String(),
				ctx.Status(),
				time.Since(start).Milliseconds(),
				ctx.URLParameters.Encode(),
				ctx.Request.UserAgent(),
				ctx.Request.Referer(),
			)
		}(start)
	}

	contentType := ctx.Response.Header().Get(contentTypeHeader)
	if stringutil.IsWhiteSpace(contentType) {
		contentType = contentTypeJSON
		ctx.Response.Header().Set(contentTypeHeader, contentType)
	}

	if contentTypeJSON == contentType {
		server.completeRequestJSON(ctx)
		return
	}

	var b []byte
	if ctx.HasError() {
		b = []byte(ctx.Error.Message)
	} else if nil != ctx.Model {
		b = []byte(fmt.Sprintf("%v", ctx.Model))
	}

	ctx.Response.WriteHeader(ctx.responseStatus)
	_ = log.Warn(ctx.Write(b))
}

func (server *RESTServer[T]) completeRequestJSON(context *Context[T]) {
	var (
		b []byte
		e error
	)
	if context.HasError() {
		b, e = json.Marshal(context.Error)
	} else if _, ok := context.Model.(string); ok {
		b = []byte(context.Model.(string))
	} else {
		b, e = json.Marshal(context.Model)
	}
	if e != nil {
		context.SetError(qerror.NewRestError("system-error", "", nil), http.StatusInternalServerError)
		b, _ = json.Marshal(context.Error)
	}
	context.Response.WriteHeader(context.responseStatus)
	_ = log.Warn(context.Write(b))
}

// ListenAndServe starts a http server listening on the address specified
// on the RESTServer instance.
func (server *RESTServer[T]) ListenAndServe() error {
	srv := &http.Server{
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		Addr:         server.Address,
		Handler:      server,
	}
	err := srv.ListenAndServe()
	return err
}

// ListenAndServeTLS starts a https server listening on the address specified
// on the RESTServer instance.
func (server *RESTServer[T]) ListenAndServeTLS(address string, port int) error {
	// qserver := &QuimbyServer{Address: addr}
	// err := http.ListenAndServeTLS(":10443", "cert.pem", "key.pem", nil)
	// log.Fatal(err)
	return nil
}
