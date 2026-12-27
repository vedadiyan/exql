/*
 * Copyright 2025 Pouya Vedadiyan
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package http

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
)

type (
	// HttpProtocol is a request or a response. It is the first argument of most functions.
	HttpProtocol interface {
		// ContentLength returns the length of the body, or -1 if it is not known.
		ContentLength() int64
		// Cookies returns the cookies.
		Cookies() []*http.Cookie
		// Form returns the values of a form that was parsed before.
		Form() url.Values
		// GetBody returns the body. It can be read again afterwards.
		GetBody() (io.ReadCloser, error)
		// Headers returns the headers.
		Headers() http.Header
		// Host returns the host of the request.
		Host() string
		// Method returns the method of the request.
		Method() string
		// Pattern returns the pattern that matched the request.
		Pattern() string
		// Proto returns the version of the protocol, such as HTTP/1.1.
		Proto() string
		// ProtoMajor returns the first part of the version.
		ProtoMajor() int
		// ProtoMinor returns the second part of the version.
		ProtoMinor() int
		// RemoteAddress returns the address of the other end of the connection.
		RemoteAddress() string
		// StatusCode returns the status of the response, or 0.
		StatusCode() int
		// Trailers returns the trailers.
		Trailers() http.Header
		// TransferEncoding returns the transfer encodings.
		TransferEncoding() []string
		// Url returns the address of the request, or nil.
		Url() *url.URL

		// Type returns request or response.
		Type() string
	}
	// httpProtocol implements HttpProtocol.
	httpProtocol[T http.Request | http.Response] struct {
		v any
	}
)

// New returns a request or a response for the functions of this library.
func New[T http.Request | http.Response](v *T) *httpProtocol[T] {
	out := new(httpProtocol[T])
	out.v = v
	return out
}

// ContentLength returns the length of the body, or -1 if it is not known.
func (hp httpProtocol[T]) ContentLength() int64 {
	switch v := hp.v.(type) {
	case *http.Request:
		{
			return v.ContentLength
		}
	case *http.Response:
		{
			return v.ContentLength
		}
	default:
		{
			return 0
		}
	}
}

// Cookies returns the cookies.
func (hp httpProtocol[T]) Cookies() []*http.Cookie {
	switch v := hp.v.(type) {
	case *http.Request:
		{
			return v.Cookies()
		}
	case *http.Response:
		{
			return v.Cookies()
		}
	default:
		{
			return nil
		}
	}
}

// Form returns the values of a form that was parsed before.
func (hp httpProtocol[T]) Form() url.Values {
	switch v := hp.v.(type) {
	case *http.Request:
		{
			return v.Form
		}
	case *http.Response:
		{
			if v.Request == nil {
				return nil
			}
			return v.Request.Form
		}
	default:
		{
			return nil
		}
	}
}

// GetBody returns the body. It can be read again afterwards.
func (hp httpProtocol[T]) GetBody() (io.ReadCloser, error) {
	switch v := hp.v.(type) {
	case *http.Request:
		{
			copy, err := io.ReadAll(v.Body)
			if err != nil {
				return nil, err
			}
			v.Body = io.NopCloser(bytes.NewBuffer(copy))
			return io.NopCloser(bytes.NewBuffer(copy)), nil
		}
	case *http.Response:
		{
			copy, err := io.ReadAll(v.Body)
			if err != nil {
				return nil, err
			}
			v.Body = io.NopCloser(bytes.NewBuffer(copy))
			return io.NopCloser(bytes.NewBuffer(copy)), nil
		}
	default:
		{
			return nil, nil
		}
	}
}

// Headers returns the headers.
func (hp httpProtocol[T]) Headers() http.Header {
	switch v := hp.v.(type) {
	case *http.Request:
		{
			return v.Header
		}
	case *http.Response:
		{
			return v.Header
		}
	default:
		{
			return nil
		}
	}
}

// Host returns the host of the request.
func (hp httpProtocol[T]) Host() string {
	switch v := hp.v.(type) {
	case *http.Request:
		{
			return v.Host
		}
	case *http.Response:
		{
			if v.Request == nil {
				return ""
			}
			return v.Request.Host
		}
	default:
		{
			return ""
		}
	}
}

// Method returns the method of the request.
func (hp httpProtocol[T]) Method() string {
	switch v := hp.v.(type) {
	case *http.Request:
		{
			return v.Method
		}
	case *http.Response:
		{
			if v.Request == nil {
				return ""
			}
			return v.Request.Method
		}
	default:
		{
			return ""
		}
	}
}

// Pattern returns the pattern that matched the request.
func (hp httpProtocol[T]) Pattern() string {
	switch v := hp.v.(type) {
	case *http.Request:
		{
			return v.Pattern
		}
	case *http.Response:
		{
			if v.Request == nil {
				return ""
			}
			return v.Request.Pattern
		}
	default:
		{
			return ""
		}
	}
}

// Proto returns the version of the protocol, such as HTTP/1.1.
func (hp httpProtocol[T]) Proto() string {
	switch v := hp.v.(type) {
	case *http.Request:
		{
			return v.Proto
		}
	case *http.Response:
		{
			return v.Proto
		}
	default:
		{
			return ""
		}
	}
}

// ProtoMajor returns the first part of the version.
func (hp httpProtocol[T]) ProtoMajor() int {
	switch v := hp.v.(type) {
	case *http.Request:
		{
			return v.ProtoMajor
		}
	case *http.Response:
		{
			return v.ProtoMajor
		}
	default:
		{
			return 0
		}
	}
}

// ProtoMinor returns the second part of the version.
func (hp httpProtocol[T]) ProtoMinor() int {
	switch v := hp.v.(type) {
	case *http.Request:
		{
			return v.ProtoMinor
		}
	case *http.Response:
		{
			return v.ProtoMinor
		}
	default:
		{
			return 0
		}
	}
}

// RemoteAddress returns the address of the other end of the connection.
func (hp httpProtocol[T]) RemoteAddress() string {
	switch v := hp.v.(type) {
	case *http.Request:
		{
			return v.RemoteAddr
		}
	case *http.Response:
		{
			if v.Request == nil {
				return ""
			}
			return v.Request.RemoteAddr
		}
	default:
		{
			return ""
		}
	}
}

// StatusCode returns the status of the response, or 0.
func (hp httpProtocol[T]) StatusCode() int {
	switch v := hp.v.(type) {
	case *http.Request:
		{
			if v.Response == nil {
				return 0
			}
			return v.Response.StatusCode
		}
	case *http.Response:
		{
			return v.StatusCode
		}
	default:
		{
			return 0
		}
	}
}

// Trailers returns the trailers.
func (hp httpProtocol[T]) Trailers() http.Header {
	switch v := hp.v.(type) {
	case *http.Request:
		{
			return v.Trailer
		}
	case *http.Response:
		{
			return v.Trailer
		}
	default:
		{
			return nil
		}
	}
}

// TransferEncoding returns the transfer encodings.
func (hp httpProtocol[T]) TransferEncoding() []string {
	switch v := hp.v.(type) {
	case *http.Request:
		{
			return v.TransferEncoding
		}
	case *http.Response:
		{
			return v.TransferEncoding
		}
	default:
		{
			return nil
		}
	}
}

// Url returns the address of the request, or nil.
func (hp httpProtocol[T]) Url() *url.URL {
	switch v := hp.v.(type) {
	case *http.Request:
		{
			return v.URL
		}
	case *http.Response:
		{
			if v.Request == nil {
				return nil
			}
			return v.Request.URL
		}
	default:
		{
			return nil
		}
	}
}

// Type returns request or response.
func (hp httpProtocol[T]) Type() string {
	switch hp.v.(type) {
	case *http.Request:
		{
			return "request"
		}
	case *http.Response:
		{
			return "response"
		}
	default:
		{
			return ""
		}
	}
}
