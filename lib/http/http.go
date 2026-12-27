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

// Package http provides the functions of the library http.
package http

import (
	"fmt"
	"io"
	"net"
	"strings"

	"github.com/vedadiyan/exql/lang"
	"github.com/vedadiyan/exql/lib"
)

// headerFn returns the function http.header.
// Retrieves a specific HTTP header value from the request context.

// headerFn returns the function http.header.
// Retrieves a specific HTTP header value from the request context.
func headerFn() (string, lang.Function) {
	name := "header"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}
		headerName, err := lib.ToString(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: header name %w", name, err)
		}

		return lang.StringValue(protocol.Headers().Get(string(headerName))), nil
	}
	return name, fn
}

// headersFn returns the function http.headers.
// Retrieves all HTTP headers from the request context.

// headersFn returns the function http.headers.
// Retrieves all HTTP headers from the request context.
func headersFn() (string, lang.Function) {
	name := "headers"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}

		value := make(lang.MapValue)

		for key, val := range protocol.Headers() {
			values := make(lang.ListValue, len(val))
			for i := 0; i < len(val); i++ {
				values[i] = lang.StringValue(val[i])
			}
			value[key] = values
		}
		return value, nil
	}
	return name, fn
}

// trailerFn returns the function http.trailer.
func trailerFn() (string, lang.Function) {
	name := "trailer"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}
		headerName, err := lib.ToString(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: header name %w", name, err)
		}

		return lang.StringValue(protocol.Trailers().Get(string(headerName))), nil
	}
	return name, fn
}

// trailersFn returns the function http.trailers.
func trailersFn() (string, lang.Function) {
	name := "trailers"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}

		value := make(lang.MapValue)

		for key, val := range protocol.Trailers() {
			values := make(lang.ListValue, len(val))
			for i := 0; i < len(val); i++ {
				values[i] = lang.StringValue(val[i])
			}
			value[key] = values
		}
		return value, nil
	}
	return name, fn
}

// routeValuesFn returns the function http.routeValues.
func routeValuesFn() (string, lang.Function) {
	name := "routeValues"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}

		value := make(lang.MapValue)
		address := protocol.Url()
		if address == nil {
			return value, nil
		}

		pattern := protocol.Pattern()
		if i := strings.IndexByte(pattern, '/'); i > 0 {
			// The method and the host are in front of the path.
			pattern = pattern[i:]
		}
		names := strings.Split(pattern, "/")
		path := strings.Split(address.Path, "/")
		for i, name := range names {
			if i >= len(path) {
				break
			}
			switch {
			case strings.HasPrefix(name, ":"):
				value[name[1:]] = lang.StringValue(path[i])
			case strings.HasPrefix(name, "{") && strings.HasSuffix(name, "...}"):
				value[name[1:len(name)-4]] = lang.StringValue(strings.Join(path[i:], "/"))
			case strings.HasPrefix(name, "{") && strings.HasSuffix(name, "}") && name != "{$}":
				value[name[1:len(name)-1]] = lang.StringValue(path[i])
			}
		}
		return value, nil
	}
	return name, fn
}

// patternFn returns the function http.pattern.
func patternFn() (string, lang.Function) {
	name := "pattern"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}

		return lang.StringValue(protocol.Pattern()), nil
	}
	return name, fn
}

// protoFn returns the function http.proto.
func protoFn() (string, lang.Function) {
	name := "proto"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}

		return lang.StringValue(protocol.Proto()), nil
	}
	return name, fn
}

// protoMajorFn returns the function http.protoMajor.
func protoMajorFn() (string, lang.Function) {
	name := "protoMajor"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}

		return lang.NumberValue(protocol.ProtoMajor()), nil
	}
	return name, fn
}

// protoMinorFn returns the function http.protoMinor.
func protoMinorFn() (string, lang.Function) {
	name := "protoMinor"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}

		return lang.NumberValue(protocol.ProtoMinor()), nil
	}
	return name, fn
}

// transferEncodingFn returns the function http.transferEncoding.
func transferEncodingFn() (string, lang.Function) {
	name := "transferEncoding"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}

		transferEncoding := protocol.TransferEncoding()

		value := make(lang.ListValue, len(transferEncoding))

		for i := 0; i < len(transferEncoding); i++ {
			value[i] = lang.StringValue(transferEncoding[i])
		}

		return value, nil
	}
	return name, fn
}

// methodFn returns the function http.method.
// Retrieves the HTTP method from the request context.

// methodFn returns the function http.method.
// Retrieves the HTTP method from the request context.
func methodFn() (string, lang.Function) {
	name := "method"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}

		return lang.StringValue(protocol.Method()), nil
	}
	return name, fn
}

// pathFn returns the function http.path.
// Retrieves the request path from the request context.

// pathFn returns the function http.path.
// Retrieves the request path from the request context.
func pathFn() (string, lang.Function) {
	name := "path"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}
		return lang.StringValue(protocol.Url().Path), nil
	}
	return name, fn
}

// queryFn returns the function http.query.
// Retrieves all query parameters from the request context.

// queryFn returns the function http.query.
// Retrieves all query parameters from the request context.
func queryFn() (string, lang.Function) {
	name := "query"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}

		value := make(lang.MapValue)
		address := protocol.Url()
		if address == nil {
			return value, nil
		}

		for key, val := range address.Query() {
			values := make(lang.ListValue, len(val))
			for i := 0; i < len(val); i++ {
				values[i] = lang.StringValue(val[i])
			}
			value[key] = values
		}
		return value, nil
	}
	return name, fn
}

// queryParamFn returns the function http.queryParam.
// Retrieves a specific query parameter value.

// queryParamFn returns the function http.queryParam.
// Retrieves a specific query parameter value.
func queryParamFn() (string, lang.Function) {
	name := "queryParam"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}
		paramName, err := lib.ToString(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: param name %w", name, err)
		}

		address := protocol.Url()
		if address == nil {
			return nil, nil
		}
		if values := address.Query()[string(paramName)]; len(values) != 0 {
			return lang.StringValue(values[0]), nil
		}
		return nil, nil
	}
	return name, fn
}

// bodyFn returns the function http.body.
// Retrieves the request body from the request context.

// bodyFn returns the function http.body.
// Retrieves the request body from the request context.
func bodyFn() (string, lang.Function) {
	name := "body"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}

		body, err := protocol.GetBody()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(body)
		if err != nil {
			return nil, err
		}
		return lang.StringValue(string(data)), nil
	}
	return name, fn
}

// statusFn returns the function http.status.
// Retrieves the HTTP status code from the request context.

// statusFn returns the function http.status.
// Retrieves the HTTP status code from the request context.
func statusFn() (string, lang.Function) {
	name := "status"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}

		return lang.NumberValue(protocol.StatusCode()), nil
	}
	return name, fn
}

// ipFn returns the function http.ip.
// Retrieves the client IP address, checking various headers and context fields.

// ipFn returns the function http.ip.
// Retrieves the client IP address, checking various headers and context fields.
func ipFn() (string, lang.Function) {
	name := "ip"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}

		// The headers with other addresses can be set by every client, so they are not
		// used. See forwardedFor.
		address := protocol.RemoteAddress()
		if host, _, err := net.SplitHostPort(address); err == nil {
			address = host
		}
		return lang.StringValue(address), nil
	}
	return name, fn
}

// forwardedForFn returns the addresses in X-Forwarded-For. Only the ones that a known
// proxy has added at the end can be trusted.

// forwardedForFn returns the function http.forwardedFor.
func forwardedForFn() (string, lang.Function) {
	name := "forwardedFor"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}
		value := make(lang.ListValue, 0)
		for _, header := range protocol.Headers()["X-Forwarded-For"] {
			for _, address := range strings.Split(header, ",") {
				value = append(value, lang.StringValue(strings.TrimSpace(address)))
			}
		}
		return value, nil
	}
	return name, fn
}

// userAgentFn returns the function http.userAgent.
// Retrieves the User-Agent header from the request.

// userAgentFn returns the function http.userAgent.
// Retrieves the User-Agent header from the request.
func userAgentFn() (string, lang.Function) {
	name := "userAgent"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}
		return lang.StringValue(protocol.Headers().Get("User-Agent")), nil
	}
	return name, fn
}

// contentTypeFn returns the function http.contentType.
// Retrieves the Content-Type header, excluding parameters.

// contentTypeFn returns the function http.contentType.
// Retrieves the Content-Type header, excluding parameters.
func contentTypeFn() (string, lang.Function) {
	name := "contentType"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}
		return lang.StringValue(protocol.Headers().Get("Content-Type")), nil
	}
	return name, fn
}

// contentLengthFn returns the function http.contentLength.
// Retrieves the Content-Length header as a number.

// contentLengthFn returns the function http.contentLength.
// Retrieves the Content-Length header as a number.
func contentLengthFn() (string, lang.Function) {
	name := "contentLength"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}
		return lang.NumberValue(protocol.ContentLength()), nil
	}
	return name, fn
}

// hostFn returns the function http.host.
// Retrieves the Host header from the request.

// hostFn returns the function http.host.
// Retrieves the Host header from the request.
func hostFn() (string, lang.Function) {
	name := "host"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}
		return lang.StringValue(protocol.Host()), nil
	}
	return name, fn
}

// schemeFn returns the function http.scheme.
// Retrieves the URL scheme (protocol) from the request.

// schemeFn returns the function http.scheme.
// Retrieves the URL scheme (protocol) from the request.
func schemeFn() (string, lang.Function) {
	name := "scheme"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}
		return lang.StringValue(protocol.Url().Scheme), nil
	}
	return name, fn
}

// portFn returns the function http.port.
// Retrieves the port number from the request.

// portFn returns the function http.port.
// Retrieves the port number from the request.
func portFn() (string, lang.Function) {
	name := "port"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}
		return lang.StringValue(protocol.Url().Port()), nil
	}
	return name, fn
}

// cookiesFn returns the function http.cookies.
// Retrieves all cookies from the request.

// cookiesFn returns the function http.cookies.
// Retrieves all cookies from the request.
func cookiesFn() (string, lang.Function) {
	name := "cookies"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}

		cookies := protocol.Cookies()

		values := make(lang.ListValue, len(cookies))

		for i := 0; i < len(cookies); i++ {
			value := make(lang.MapValue)
			ref := cookies[i]
			value["domain"] = lang.StringValue(ref.Domain)
			value["expires"] = lang.StringValue(ref.Expires.String())
			value["httpOnly"] = lang.BoolValue(ref.HttpOnly)
			value["maxAge"] = lang.NumberValue(ref.MaxAge)
			value["name"] = lang.StringValue(ref.Name)
			value["partitioned"] = lang.BoolValue(ref.Partitioned)
			value["path"] = lang.StringValue(ref.Path)
			value["quoted"] = lang.BoolValue(ref.Quoted)
			value["raw"] = lang.StringValue(ref.Raw)
			value["rawExpires"] = lang.StringValue(ref.RawExpires)
			value["sameSite"] = lang.NumberValue(ref.SameSite)
			value["secure"] = lang.BoolValue(ref.Secure)
			unparsed := make(lang.ListValue, len(ref.Unparsed))
			for x := 0; x < len(ref.Unparsed); x++ {
				unparsed[x] = lang.StringValue(ref.Unparsed[x])
			}
			value["unparsed"] = unparsed
			value["value"] = lang.StringValue(ref.Value)
			values[i] = value
		}

		return values, nil
	}
	return name, fn
}

// cookieFn returns the function http.cookie.
// Retrieves a specific cookie value.

// cookieFn returns the function http.cookie.
// Retrieves a specific cookie value.
func cookieFn() (string, lang.Function) {
	name := "cookie"
	_, Cookies := cookiesFn()
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		cookies, err := Cookies(args[:1])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		cookieName, err := lib.ToString(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: cookie name %w", name, err)
		}

		if cookies, ok := cookies.(lang.ListValue); ok {
			for _, item := range cookies {
				if item, ok := item.(lang.MapValue); ok && item["name"] == cookieName {
					return item, nil
				}
			}
		}
		return nil, nil
	}
	return name, fn
}

// urlFn returns the function http.url.
func urlFn() (string, lang.Function) {
	name := "url"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}

		url := protocol.Url()

		value := make(lang.MapValue)
		if url == nil {
			return value, nil
		}
		value["forceQuery"] = lang.BoolValue(url.ForceQuery)
		value["fragment"] = lang.StringValue(url.Fragment)
		value["host"] = lang.StringValue(url.Host)
		value["omitHost"] = lang.BoolValue(url.OmitHost)
		value["opaque"] = lang.StringValue(url.Opaque)
		value["path"] = lang.StringValue(url.Path)
		value["rawFragment"] = lang.StringValue(url.RawFragment)
		value["rawPath"] = lang.StringValue(url.RawPath)
		value["rawQuery"] = lang.StringValue(url.RawQuery)
		value["scheme"] = lang.StringValue(url.Scheme)
		user := make(lang.MapValue)
		password, _ := url.User.Password()
		user["username"] = lang.StringValue(url.User.Username())
		user["password"] = lang.StringValue(password)
		value["user"] = user

		return value, nil
	}
	return name, fn
}

// refererFn returns the function http.referer.
// Retrieves the Referer header from the request.

// refererFn returns the function http.referer.
// Retrieves the Referer header from the request.
func refererFn() (string, lang.Function) {
	name := "referer"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}
		return lang.StringValue(protocol.Headers().Get("Referer")), nil
	}
	return name, fn
}

// authorizationFn returns the function http.authorization.
// Retrieves the Authorization header from the request.

// authorizationFn returns the function http.authorization.
// Retrieves the Authorization header from the request.
func authorizationFn() (string, lang.Function) {
	name := "authorization"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}
		return lang.StringValue(protocol.Headers().Get("Authorization")), nil
	}
	return name, fn
}

// acceptFn returns the function http.accept.
// Retrieves the Accept header from the request.

// acceptFn returns the function http.accept.
// Retrieves the Accept header from the request.
func acceptFn() (string, lang.Function) {
	name := "accept"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		protocol, ok := args[0].(HttpProtocol)
		if !ok {
			return nil, lib.ArgumenErrorType(name, 0, "HttpProtocol", args[0])
		}
		return lang.StringValue(protocol.Headers().Get("Accept")), nil
	}
	return name, fn
}

// httpFunctions lists the functions of this library.
var httpFunctions = []func() (string, lang.Function){
	headerFn,
	headersFn,
	methodFn,
	pathFn,
	queryFn,
	queryParamFn,
	bodyFn,
	statusFn,
	ipFn,
	forwardedForFn,
	userAgentFn,
	contentTypeFn,
	contentLengthFn,
	hostFn,
	schemeFn,
	portFn,
	cookiesFn,
	cookieFn,
	refererFn,
	authorizationFn,
	acceptFn,
	trailerFn,
	trailersFn,
	routeValuesFn,
	patternFn,
	protoFn,
	protoMajorFn,
	protoMinorFn,
	transferEncodingFn,
	urlFn,
}

// Export returns the functions of this library by their names.
func Export() map[string]lang.Function {
	out := make(map[string]lang.Function)
	for _, value := range httpFunctions {
		name, fn := value()
		out[name] = fn
	}
	return out
}
