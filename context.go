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

// Package exql evaluates expressions, for example as rules in a configuration.
package exql

import (
	"github.com/vedadiyan/exql/lang"
	"github.com/vedadiyan/exql/lib/crypt"
	"github.com/vedadiyan/exql/lib/http"
	"github.com/vedadiyan/exql/lib/ip"
	"github.com/vedadiyan/exql/lib/json"
	"github.com/vedadiyan/exql/lib/list"
	maps "github.com/vedadiyan/exql/lib/map"
	"github.com/vedadiyan/exql/lib/math"
	str "github.com/vedadiyan/exql/lib/string"
	"github.com/vedadiyan/exql/lib/time"
	types "github.com/vedadiyan/exql/lib/type"
	"github.com/vedadiyan/exql/lib/url"
	"github.com/vedadiyan/exql/lib/util"
)

// DefaultContext is a Context with variables and functions in maps.
type DefaultContext struct {
	values map[string]lang.Value
	funcs  map[string]lang.Function
}

// DefaultContextOption configures a DefaultContext.
type DefaultContextOption func(*DefaultContext)

// WithFunctions sets the functions that do not belong to a library.
func WithFunctions(funcs map[string]lang.Function) DefaultContextOption {
	return func(dc *DefaultContext) {
		dc.funcs = funcs
	}
}

// WithBuiltInLibrary adds the libraries of Exports.
func WithBuiltInLibrary() DefaultContextOption {
	return func(dc *DefaultContext) {
		dc.values = Exports()
	}
}

// NewDefaultContext returns a context for an evaluation.
func NewDefaultContext(opts ...DefaultContextOption) *DefaultContext {
	out := new(DefaultContext)

	for _, opt := range opts {
		opt(out)
	}

	if out.values == nil {
		out.values = make(map[string]lang.Value)
	}

	if out.funcs == nil {
		out.funcs = make(map[string]lang.Function)
	}
	return out
}

// SetVariable sets a variable. It must not be used during an evaluation.
func (c *DefaultContext) SetVariable(name string, value lang.Value) {
	c.values[name] = value
}

// SetFunction sets a function. It must not be used during an evaluation.
func (c *DefaultContext) SetFunction(name string, function lang.Function) {
	c.funcs[name] = function
}

// GetVariable returns a variable, or nil.
func (c *DefaultContext) GetVariable(name string) lang.Value {
	return c.values[name]
}

// GetFunction returns a function, or nil.
func (c *DefaultContext) GetFunction(name string) lang.Function {
	return c.funcs[name]
}

// Exports returns the libraries by their names.
func Exports() map[string]lang.Value {
	return map[string]lang.Value{
		"crypt":  NewDefaultContext(WithFunctions(crypt.Export())),
		"http":   NewDefaultContext(WithFunctions(http.Export())),
		"ip":     NewDefaultContext(WithFunctions(ip.Export())),
		"json":   NewDefaultContext(WithFunctions(json.Export())),
		"list":   NewDefaultContext(WithFunctions(list.Export())),
		"map":    NewDefaultContext(WithFunctions(maps.Export())),
		"math":   NewDefaultContext(WithFunctions(math.Export())),
		"string": NewDefaultContext(WithFunctions(str.Export())),
		"time":   NewDefaultContext(WithFunctions(time.Export())),
		"type":   NewDefaultContext(WithFunctions(types.Export())),
		"url":    NewDefaultContext(WithFunctions(url.Export())),
		"util":   NewDefaultContext(WithFunctions(util.Export())),
	}
}
