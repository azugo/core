package http

import (
	"bytes"
	"fmt"
	"io"

	"github.com/goccy/go-json"
	"github.com/valyala/bytebufferpool"
	"github.com/valyala/fasthttp"
)

// Response represents HTTP response.
//
// It is forbidden copying Response instances. Create new instances
// and use CopyTo instead.
//
// Response instance MUST NOT be used from concurrently running goroutines.
type Response struct {
	*fasthttp.Response

	// maxBodySize is the response size limit of the client that read the response.
	maxBodySize int
}

// Success returns true if the response status code is 2xx.
func (r Response) Success() bool {
	return r.StatusCode()/100 == 2
}

// Error if the response status code is not 2xx.
func (r Response) Error() error {
	if r.Success() {
		return nil
	}

	switch r.StatusCode() {
	case StatusForbidden:
		return ForbiddenError{}
	case StatusNotFound:
		return NotFoundError{}
	case StatusUnauthorized:
		return UnauthorizedError{}
	default:
		limit := 1024 * 1024 // 1 MiB
		if r.maxBodySize > 0 && r.maxBodySize < limit {
			limit = r.maxBodySize
		}

		enc := r.Header.ContentEncoding()
		isJSON := bytes.Equal(r.Header.ContentType(), strContentTypeJSON)

		// Only the first 100 bytes of a body that is not JSON make the message.
		decodeLimit := limit
		if !isJSON {
			decodeLimit = min(limit, 100)
		}

		if r.IsBodyStream() {
			readLimit := limit
			if len(enc) == 0 {
				readLimit = decodeLimit
			}

			raw, _ := r.ReadBody(readLimit)
			r.SetBodyRaw(raw)
		}

		buf := bytebufferpool.Get()
		defer bytebufferpool.Put(buf)

		// The Append functions keep what they decoded before hitting the limit.
		var body []byte

		switch {
		case len(enc) == 0:
			body = r.Body()
		case bytes.EqualFold(enc, []byte("gzip")), bytes.EqualFold(enc, []byte("x-gzip")):
			buf.B, _ = fasthttp.AppendGunzipBytesWithLimit(buf.B[:0], r.Body(), decodeLimit)
			body = buf.B
		case bytes.EqualFold(enc, []byte("deflate")):
			buf.B, _ = fasthttp.AppendInflateBytesWithLimit(buf.B[:0], r.Body(), decodeLimit)
			body = buf.B
		case bytes.EqualFold(enc, []byte("br")):
			buf.B, _ = fasthttp.AppendUnbrotliBytesWithLimit(buf.B[:0], r.Body(), decodeLimit)
			body = buf.B
		case bytes.EqualFold(enc, []byte("zstd")):
			buf.B, _ = fasthttp.AppendUnzstdBytesWithLimit(buf.B[:0], r.Body(), decodeLimit)
			body = buf.B
		}

		if len(body) > 0 && isJSON {
			e := ErrorResponse{}
			if err := json.Unmarshal(body, &e); err == nil && len(e.Errors) > 0 {
				return e
			}
		}

		bodyLen := len(body)
		if bodyLen > 0 {
			if bodyLen > 100 {
				bodyLen = 100
			}

			body = append([]byte(": "), body[:bodyLen]...)
		}

		return fmt.Errorf("unexpected response status %d%s", r.StatusCode(), body)
	}
}

// ReadBody returns at most limit bytes of the response body and closes the body stream.
//
// Returns ErrBodyTooLarge with the truncated body if the body exceeds limit.
func (r Response) ReadBody(limit int) ([]byte, error) {
	stream := r.BodyStream()
	if stream == nil {
		body := r.Body()
		if len(body) > limit {
			return body[:limit], fasthttp.ErrBodyTooLarge
		}

		return body, nil
	}

	closer, ok := stream.(fasthttp.ReadCloserWithError)
	if !ok {
		_ = r.CloseBodyStream()

		return nil, fmt.Errorf("unexpected body stream type %T", stream)
	}

	body, err := io.ReadAll(io.LimitReader(stream, int64(limit)+1))
	if err != nil {
		_ = closer.CloseWithError(err)

		return body, err
	}

	if len(body) > limit {
		_ = closer.CloseWithError(fasthttp.ErrBodyTooLarge)

		return body[:limit], fasthttp.ErrBodyTooLarge
	}

	return body, r.CloseBodyStream()
}

// NewResponse returns a new response instance.
//
// The returned response must be released after use by calling ReleaseResponse.
func (c client) NewResponse() *Response {
	v := c.ResponsePool.Get()
	if v == nil {
		return &Response{
			Response: fasthttp.AcquireResponse(),
		}
	}

	res, _ := v.(*Response)
	res.Response = fasthttp.AcquireResponse()

	return res
}

// ReleaseResponse releases the response instance.
func (c client) ReleaseResponse(res *Response) {
	r := res.Response
	res.Response = nil
	res.maxBodySize = 0

	fasthttp.ReleaseResponse(r)
	c.ResponsePool.Put(res)
}
