package http

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"strings"
	"testing"
	"time"

	"github.com/go-quicktest/qt"
	"github.com/valyala/fasthttp"
)

type date struct {
	time.Time
}

func (t date) String() string {
	y, m, d := t.Date()
	return fmt.Sprintf("%04d-%02d-%02d", y, int(m), d)
}

func (t date) MarshalJSON() ([]byte, error) {
	return []byte(t.Format(`"2006-01-02"`)), nil
}

func (t *date) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	tt, err := time.Parse(`"2006-01-02"`, string(data))
	if err != nil {
		// If parsing as pure date fails, try parsing as timestamp
		tt, err = time.Parse(fmt.Sprintf(`"%s"`, time.RFC3339Nano), string(data))
		if err != nil {
			return err
		}
	}

	*t = date{tt}

	return nil
}

func TestUserAgent(t *testing.T) {
	c := NewClient()
	qt.Check(t, qt.Equals(c.UserAgent(), "Azugo/dev"))
}

func TestGetRequest(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		if string(ctx.UserAgent()) != "Azugo/dev" {
			ctx.SetStatusCode(StatusTeapot)
			return
		}

		if !Method(ctx.Request.Header.Method()).IsGet() {
			ctx.SetStatusCode(StatusMethodNotAllowed)
			return
		}

		if string(ctx.QueryArgs().Peek("name")) != "John Doe" {
			ctx.SetStatusCode(StatusBadRequest)
			return
		}

		ctx.SetBodyString("Hello World")
		ctx.SetStatusCode(StatusOK)
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext(), BaseURL("http://localhost:8080"))
	body, err := c.Get("/", WithQueryArg("name", "Test"), WithQueryArg("name", "John Doe", true))
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.Equals(string(body), "Hello World"))
}

func TestGetJSONRequest(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		if !Method(ctx.Request.Header.Method()).IsGet() {
			ctx.SetStatusCode(StatusMethodNotAllowed)
			return
		}

		ctx.SetContentTypeBytes(strContentTypeJSON)
		ctx.SetBodyString(`{"date":"2023-12-01", "message":"Hello World"}`)
		ctx.SetStatusCode(StatusOK)
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext())

	ret := struct {
		Date    *date  `json:"date"`
		Message string `json:"message"`
	}{}

	err := c.GetJSON("http://localhost:8080", &ret)
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.Equals(ret.Date.String(), "2023-12-01"))
	qt.Check(t, qt.Equals(ret.Message, "Hello World"))
}

func TestQueryRequest(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		if !Method(ctx.Request.Header.Method()).IsQuery() {
			ctx.SetStatusCode(StatusMethodNotAllowed)
			return
		}

		if !bytes.Equal(ctx.Request.Header.ContentType(), strContentTypeJSON) {
			ctx.SetStatusCode(StatusUnprocessableEntity)
			return
		}

		if string(ctx.Request.Body()) != `{"message":"Hello World"}` {
			ctx.SetStatusCode(StatusBadRequest)
			return
		}

		ctx.SetBodyString("OK")
		ctx.SetStatusCode(StatusOK)
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext())
	resp, err := c.Query("http://localhost:8080", []byte(`{"message":"Hello World"}`), WithHeader(HeaderContentType, ContentTypeJSON))
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.Equals(string(resp), "OK"))
}

func TestQueryJSONRequest(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		if !Method(ctx.Request.Header.Method()).IsQuery() {
			ctx.SetStatusCode(StatusMethodNotAllowed)
			return
		}

		if !bytes.Equal(ctx.Request.Header.ContentType(), strContentTypeJSON) {
			ctx.SetStatusCode(StatusUnprocessableEntity)
			return
		}

		if string(ctx.Request.Body()) != `{"message":"Hello World"}` {
			ctx.SetStatusCode(StatusBadRequest)
			return
		}

		ctx.SetContentTypeBytes(strContentTypeJSON)
		ctx.SetBodyString(`{"status":true}`)
		ctx.SetStatusCode(StatusOK)
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext())
	req := struct {
		Message string `json:"message"`
	}{
		Message: "Hello World",
	}

	resp := struct {
		Status bool `json:"status"`
	}{}

	err := c.QueryJSON("http://localhost:8080", req, &resp)
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.IsTrue(resp.Status))
}

func TestQueryFormRequest(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		if !Method(ctx.Request.Header.Method()).IsQuery() {
			ctx.SetStatusCode(StatusMethodNotAllowed)
			return
		}

		if string(ctx.Request.Header.ContentType()) != ContentTypeFormURLEncoded {
			ctx.SetStatusCode(StatusUnprocessableEntity)
			return
		}

		if string(ctx.Request.PostArgs().Peek("message")) != "Hello World" {
			ctx.SetStatusCode(StatusBadRequest)
			return
		}

		ctx.SetBodyString("OK")
		ctx.SetStatusCode(StatusOK)
	}

	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext())
	resp, err := c.QueryForm("http://localhost:8080", map[string][]string{"message": {"Hello World"}})
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.Equals(string(resp), "OK"))
}

func TestPostRequest(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		if !Method(ctx.Request.Header.Method()).IsPost() {
			ctx.SetStatusCode(StatusMethodNotAllowed)
			return
		}

		if !bytes.Equal(ctx.Request.Header.ContentType(), strContentTypeJSON) {
			ctx.SetStatusCode(StatusUnprocessableEntity)
			return
		}

		if string(ctx.Request.Body()) != `{"message":"Hello World"}` {
			ctx.SetStatusCode(StatusBadRequest)
			return
		}

		ctx.SetBodyString("OK")
		ctx.SetStatusCode(StatusOK)
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext())
	resp, err := c.Post("http://localhost:8080", []byte(`{"message":"Hello World"}`), WithHeader(HeaderContentType, ContentTypeJSON))
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.Equals(string(resp), "OK"))
}

func TestPostJSONRequest(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		if !Method(ctx.Request.Header.Method()).IsPost() {
			ctx.SetStatusCode(StatusMethodNotAllowed)
			return
		}

		if !bytes.Equal(ctx.Request.Header.ContentType(), strContentTypeJSON) {
			ctx.SetStatusCode(StatusUnprocessableEntity)
			return
		}

		if string(ctx.Request.Body()) != `{"message":"Hello World"}` {
			ctx.SetStatusCode(StatusBadRequest)
			return
		}

		ctx.SetContentTypeBytes(strContentTypeJSON)
		ctx.SetBodyString(`{"status":true}`)
		ctx.SetStatusCode(StatusOK)
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext())
	req := struct {
		Message string `json:"message"`
	}{
		Message: "Hello World",
	}

	resp := struct {
		Status bool `json:"status"`
	}{}

	err := c.PostJSON("http://localhost:8080", req, &resp)
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.IsTrue(resp.Status))
}

func TestPostFormRequest(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		if !Method(ctx.Request.Header.Method()).IsPost() {
			ctx.SetStatusCode(StatusMethodNotAllowed)
			return
		}

		if string(ctx.Request.Header.ContentType()) != ContentTypeFormURLEncoded {
			ctx.SetStatusCode(StatusUnprocessableEntity)
			return
		}

		if string(ctx.Request.PostArgs().Peek("message")) != "Hello World" {
			ctx.SetStatusCode(StatusBadRequest)
			return
		}

		ctx.SetBodyString("OK")
		ctx.SetStatusCode(StatusOK)
	}

	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext())
	resp, err := c.PostForm("http://localhost:8080", map[string][]string{"message": {"Hello World"}})
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.Equals(string(resp), "OK"))
}

func TestPostMultipartFormRequest(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		if !Method(ctx.Request.Header.Method()).IsPost() {
			ctx.SetStatusCode(StatusMethodNotAllowed)
			return
		}

		if !strings.HasPrefix(string(ctx.Request.Header.ContentType()), ContentTypeMultipartFormData) {
			ctx.SetStatusCode(StatusUnprocessableEntity)
			return
		}

		form, err := ctx.Request.MultipartForm()
		if err != nil {
			ctx.SetStatusCode(StatusInternalServerError)
			return
		}
		if form.Value["message"][0] != "Hello World" {
			ctx.SetStatusCode(StatusBadRequest)
			return
		}

		ctx.SetBodyString("OK")
		ctx.SetStatusCode(StatusOK)
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext())
	form := new(multipart.Form)
	form.Value = map[string][]string{
		"message": {"Hello World"},
	}

	resp, err := c.PostMultipartForm("http://localhost:8080", form)
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.Equals(string(resp), "OK"))
}

func TestPutRequest(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		if !Method(ctx.Request.Header.Method()).IsPut() {
			ctx.SetStatusCode(StatusMethodNotAllowed)
			return
		}

		if !bytes.Equal(ctx.Request.Header.ContentType(), strContentTypeJSON) {
			ctx.SetStatusCode(StatusUnprocessableEntity)
			return
		}

		if string(ctx.Request.Body()) != `{"message":"Hello World"}` {
			ctx.SetStatusCode(StatusBadRequest)
			return
		}

		ctx.SetBodyString("OK")
		ctx.SetStatusCode(StatusOK)
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext())
	resp, err := c.Put("http://localhost:8080", []byte(`{"message":"Hello World"}`), WithHeader(HeaderContentType, ContentTypeJSON))
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.Equals(string(resp), "OK"))
}

func TestPutJSONRequest(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		if !Method(ctx.Request.Header.Method()).IsPut() {
			ctx.SetStatusCode(StatusMethodNotAllowed)
			return
		}

		if !bytes.Equal(ctx.Request.Header.ContentType(), strContentTypeJSON) {
			ctx.SetStatusCode(StatusUnprocessableEntity)
			return
		}

		if string(ctx.Request.Body()) != `{"message":"Hello World"}` {
			ctx.SetStatusCode(StatusBadRequest)
			return
		}

		ctx.SetContentTypeBytes(strContentTypeJSON)
		ctx.SetBodyString(`{"status":true}`)
		ctx.SetStatusCode(StatusOK)
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext())
	req := struct {
		Message string `json:"message"`
	}{
		Message: "Hello World",
	}

	resp := struct {
		Status bool `json:"status"`
	}{}

	err := c.PutJSON("http://localhost:8080", req, &resp)
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.IsTrue(resp.Status))
}

func TestPatchRequest(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		if !Method(ctx.Request.Header.Method()).IsPatch() {
			ctx.SetStatusCode(StatusMethodNotAllowed)
			return
		}

		if !bytes.Equal(ctx.Request.Header.ContentType(), strContentTypeJSON) {
			ctx.SetStatusCode(StatusUnprocessableEntity)
			return
		}

		if string(ctx.Request.Body()) != `{"message":"Hello World"}` {
			ctx.SetStatusCode(StatusBadRequest)
			return
		}

		ctx.SetBodyString("OK")
		ctx.SetStatusCode(StatusOK)
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext())
	resp, err := c.Patch("http://localhost:8080", []byte(`{"message":"Hello World"}`), WithHeader(HeaderContentType, ContentTypeJSON))
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.Equals(string(resp), "OK"))
}

func TestPatchJSONRequest(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		if !Method(ctx.Request.Header.Method()).IsPatch() {
			ctx.SetStatusCode(StatusMethodNotAllowed)
			return
		}

		if !bytes.Equal(ctx.Request.Header.ContentType(), strContentTypeJSON) {
			ctx.SetStatusCode(StatusUnprocessableEntity)
			return
		}

		if string(ctx.Request.Body()) != `{"message":"Hello World"}` {
			ctx.SetStatusCode(StatusBadRequest)
			return
		}

		ctx.SetContentTypeBytes(strContentTypeJSON)
		ctx.SetBodyString(`{"status":true}`)
		ctx.SetStatusCode(StatusOK)
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext())
	req := struct {
		Message string `json:"message"`
	}{
		Message: "Hello World",
	}

	resp := struct {
		Status bool `json:"status"`
	}{}

	err := c.PatchJSON("http://localhost:8080", req, &resp)
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.IsTrue(resp.Status))
}

func TestDeleteRequest(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		if !Method(ctx.Request.Header.Method()).IsDelete() {
			ctx.SetStatusCode(StatusMethodNotAllowed)
			return
		}

		ctx.SetStatusCode(StatusOK)
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext())
	_, err := c.Delete("http://localhost:8080")
	qt.Assert(t, qt.IsNil(err))
}

func TestDeleteJSONRequest(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		if !Method(ctx.Request.Header.Method()).IsDelete() {
			ctx.SetStatusCode(StatusMethodNotAllowed)
			return
		}

		if !bytes.Equal(ctx.Request.Header.ContentType(), strContentTypeJSON) {
			ctx.SetStatusCode(StatusUnprocessableEntity)
			return
		}

		if string(ctx.Request.Body()) != `{"message":"Hello World"}` {
			ctx.SetStatusCode(StatusBadRequest)
			return
		}

		ctx.SetContentTypeBytes(strContentTypeJSON)
		ctx.SetBodyString(`{"status":true}`)
		ctx.SetStatusCode(StatusOK)
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext())
	req := struct {
		Message string `json:"message"`
	}{
		Message: "Hello World",
	}

	resp := struct {
		Status bool `json:"status"`
	}{}

	err := c.DeleteJSON("http://localhost:8080", req, &resp)
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.IsTrue(resp.Status))
}

func TestWithAuthorizationHeader(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		if auth := ctx.Request.Header.Peek(HeaderAuthorization); auth == nil || string(auth) != "Bearer 123456" {
			ctx.SetStatusCode(StatusUnauthorized)
			return
		}
		ctx.SetBodyString("Hello World")
		ctx.SetStatusCode(StatusOK)
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext())
	body, err := c.Get("http://localhost:8080", WithHeader(HeaderAuthorization, "Bearer 123456"))
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.Equals(string(body), "Hello World"))
}

func TestInstrumentation(t *testing.T) {
	delay := 250 * time.Millisecond

	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		time.Sleep(delay)
		ctx.SetStatusCode(StatusOK)
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext(), Instrumenter(func(ctx context.Context, op string, args ...any) func(err error) {
		qt.Check(t, qt.Equals(op, InstrumentationRequest))

		s := time.Now()

		return func(err error) {
			qt.Check(t, qt.IsNil(err))
			qt.Check(t, qt.IsTrue(time.Since(s) > delay))
		}
	}))

	_, _ = c.Get("http://localhost:8080")
}

func TestClientRequestReuse(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		ctx.SetStatusCode(StatusOK)
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext(), BaseURL("http://localhost:8080"))
	body, err := c.Get("/")
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.Equals(string(body), ""))

	body, err = c.Get("/")
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.Equals(string(body), ""))
}

func TestClientWithConfiguration(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		ctx.SetStatusCode(StatusOK)
	}
	s.Start()
	defer s.Stop()

	cfg := &Configuration{
		Clients: map[string]NamedClient{
			"test": {
				BaseURL: "http://localhost:8080",
			},
		},
	}

	c, err := NewClient(s.DialContext(), cfg).WithConfiguration("test")
	qt.Assert(t, qt.IsNil(err))

	body, err := c.Get("/")
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.Equals(string(body), ""))
}

func TestClientWithOptionsKeepsSettings(t *testing.T) {
	c := NewClient(StreamResponse(true), Timeout(5*time.Second), MaxResponseBody(1024)).WithOptions(UserAgent("test"))

	fc := c.(*client).c
	qt.Check(t, qt.Equals(fc.Name, "test"))
	qt.Check(t, qt.IsTrue(fc.StreamResponseBody))
	qt.Check(t, qt.Equals(fc.ReadTimeout, 5*time.Second))
	qt.Check(t, qt.Equals(fc.WriteTimeout, 5*time.Second))
	qt.Check(t, qt.Equals(fc.MaxResponseBodySize, 1024))
}

func TestResponseReadBody(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		ctx.SetBodyString("Hello World")
	}
	s.Start()
	defer s.Stop()

	tests := []struct {
		name   string
		stream bool
		limit  int
		body   string
		err    error
	}{
		{name: "buffered", limit: 11, body: "Hello World"},
		{name: "buffered too large", limit: 5, body: "Hello", err: fasthttp.ErrBodyTooLarge},
		{name: "stream", stream: true, limit: 11, body: "Hello World"},
		{name: "stream too large", stream: true, limit: 5, body: "Hello", err: fasthttp.ErrBodyTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewClient(s.DialContext(), StreamResponse(tt.stream))

			req := c.NewRequest()
			defer c.ReleaseRequest(req)

			resp := c.NewResponse()
			defer c.ReleaseResponse(resp)

			req.SetRequestURI("http://localhost:8080/")
			qt.Assert(t, qt.IsNil(c.Do(req, resp)))

			body, err := resp.ReadBody(tt.limit)
			qt.Check(t, qt.ErrorIs(err, tt.err))
			qt.Check(t, qt.Equals(string(body), tt.body))
		})
	}
}

func TestGetRequestLimitsDecodedBody(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		ctx.Response.Header.Set(HeaderContentEncoding, "gzip")
		ctx.SetBody(fasthttp.AppendGzipBytes(nil, make([]byte, 1<<20)))
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext(), MaxResponseBody(64<<10))
	_, err := c.Get("http://localhost:8080/")
	qt.Check(t, qt.ErrorIs(err, fasthttp.ErrBodyTooLarge))
}

func TestClientWithConfigurationMaxResponseBody(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		ctx.SetBody(make([]byte, 64<<10))
	}
	s.Start()
	defer s.Stop()

	cfg := &Configuration{
		Clients: map[string]NamedClient{
			"small": {BaseURL: "http://localhost:8080", MaxResponseBody: 1024},
			"plain": {BaseURL: "http://localhost:8080"},
		},
	}

	base := NewClient(s.DialContext(), cfg)

	small, err := base.WithConfiguration("small")
	qt.Assert(t, qt.IsNil(err))

	_, err = small.Get("/")
	qt.Check(t, qt.ErrorIs(err, fasthttp.ErrBodyTooLarge))

	again, err := base.WithConfiguration("small")
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.Equals(again.(*client).c, small.(*client).c))

	plain, err := base.WithConfiguration("plain")
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.Equals(plain.(*client).c, base.(*client).c))

	body, err := plain.Get("/")
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.HasLen(body, 64<<10))

	// A named client derives from the root client, not from the one it is called on.
	chained, err := small.WithConfiguration("plain")
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.Equals(chained.(*client).c, base.(*client).c))

	// A changed limit gets a new client instead of the cached one.
	cfg.Clients["small"] = NamedClient{BaseURL: "http://localhost:8080", MaxResponseBody: 128 << 10}

	larger, err := base.WithConfiguration("small")
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.Equals(larger.(*client).c.MaxResponseBodySize, 128<<10))

	body, err = larger.Get("/")
	qt.Assert(t, qt.IsNil(err))
	qt.Check(t, qt.HasLen(body, 64<<10))
}

func TestGetRequestLimitsStreamedBody(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		if string(ctx.Path()) == "/error" {
			ctx.SetStatusCode(StatusInternalServerError)
		}

		ctx.SetBody(bytes.Repeat([]byte("x"), 4<<20))
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext(), StreamResponse(true), MaxResponseBody(64<<10))

	_, err := c.Get("http://localhost:8080/")
	qt.Check(t, qt.ErrorIs(err, fasthttp.ErrBodyTooLarge))

	// Unlimited, a streamed error body is still read only up to the excerpt cap.
	_, err = NewClient(s.DialContext(), StreamResponse(true)).Get("http://localhost:8080/error")
	qt.Check(t, qt.ErrorMatches(err, "unexpected response status 500: x{100}"))
}

func TestResponseErrorKeepsExcerptOfLargeBody(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		ctx.SetStatusCode(StatusBadGateway)
		ctx.Response.Header.Set(HeaderContentEncoding, "gzip")
		ctx.SetBody(fasthttp.AppendGzipBytes(nil, bytes.Repeat([]byte("x"), 2<<20)))
	}
	s.Start()
	defer s.Stop()

	_, err := NewClient(s.DialContext()).Get("http://localhost:8080/")
	qt.Check(t, qt.ErrorMatches(err, "unexpected response status 502: x{100}"))
}

func TestResponseErrorUsesSmallerClientLimit(t *testing.T) {
	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		ctx.SetStatusCode(StatusBadGateway)
		ctx.Response.Header.Set(HeaderContentEncoding, "gzip")
		ctx.SetBody(fasthttp.AppendGzipBytes(nil, bytes.Repeat([]byte("x"), 64<<10)))
	}
	s.Start()
	defer s.Stop()

	c := NewClient(s.DialContext(), MaxResponseBody(1024))

	resp := c.NewResponse()
	defer c.ReleaseResponse(resp)

	req := c.NewRequest()
	defer c.ReleaseRequest(req)
	qt.Assert(t, qt.IsNil(req.SetRequestURL("http://localhost:8080/")))
	qt.Assert(t, qt.IsNil(c.Do(req, resp)))

	qt.Check(t, qt.Equals(resp.maxBodySize, 1024))
	qt.Check(t, qt.ErrorMatches(resp.Error(), "unexpected response status 502: x{100}"))
}

func TestResponseErrorDecodesCompressedJSON(t *testing.T) {
	// Longer than the 100-byte excerpt, so the whole JSON body must be decoded.
	msg := strings.Repeat("m", 200)

	s := newTestHttpServer()
	s.Handler = func(ctx *fasthttp.RequestCtx) {
		ctx.SetStatusCode(StatusBadRequest)
		ctx.SetContentTypeBytes(strContentTypeJSON)
		ctx.Response.Header.Set(HeaderContentEncoding, "gzip")
		ctx.SetBody(fasthttp.AppendGzipBytes(nil, []byte(`{"errors":[{"type":"Bad","message":"`+msg+`"}]}`)))
	}
	s.Start()
	defer s.Stop()

	for range 3 {
		_, err := NewClient(s.DialContext()).Get("http://localhost:8080/")

		var e ErrorResponse
		qt.Assert(t, qt.ErrorAs(err, &e))
		qt.Check(t, qt.Equals(e.Errors[0].Message, msg))
	}
}
