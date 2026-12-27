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
package exql

import (
	"fmt"
	"strings"
	"testing"

	"github.com/vedadiyan/exql/lang"
	"github.com/vedadiyan/exql/lib/math"
	types "github.com/vedadiyan/exql/lib/type"
)

// Every function has to return an error for arguments that it cannot use.
func TestLibrariesDoNotPanic(t *testing.T) {
	libraries := Exports()
	libraries["math"] = NewDefaultContext(WithFunctions(math.Export()))
	libraries["type"] = NewDefaultContext(WithFunctions(types.Export()))
	list := func() lang.Value { return lang.ListValue{lang.NumberValue(1), lang.StringValue("a"), nil} }
	values := []func() lang.Value{
		func() lang.Value { return nil },
		func() lang.Value { return lang.StringValue("") },
		func() lang.Value { return lang.StringValue("a.b[0]") },
		func() lang.Value { return lang.StringValue("10.0.0.0/30") },
		func() lang.Value { return lang.StringValue("::1") },
		func() lang.Value { return lang.StringValue("10.0.0.1") },
		func() lang.Value { return lang.StringValue(`{"a":{"b":[1,{"c":2}]}}`) },
		func() lang.Value { return lang.StringValue("https://u:p@example.com:80/a/../b?x=1#f") },
		func() lang.Value { return lang.StringValue("2024-01-02T03:04:05Z") },
		func() lang.Value { return lang.NumberValue(-1) },
		func() lang.Value { return lang.NumberValue(2.5) },
		func() lang.Value { return lang.NumberValue(40) },
		func() lang.Value { return lang.BoolValue(true) },
		list,
		func() lang.Value { return lang.ListValue{} },
		func() lang.Value { return lang.MapValue{"a": lang.MapValue{"b": lang.NumberValue(1)}, "c": list()} },
	}
	call := func(name string, fn lang.Function, args []lang.Value) {
		defer func() {
			if p := recover(); p != nil {
				t.Errorf("%s(%s): %v", name, fmt.Sprintf("%#v", args), p)
			}
		}()
		_, _ = fn(args)
	}
	for library, context := range libraries {
		for name, fn := range context.(*DefaultContext).funcs {
			if strings.HasPrefix(strings.ToLower(name), "sleep") {
				continue
			}
			name = library + "." + name
			call(name, fn, nil)
			call(name, fn, make([]lang.Value, 9))
			for _, a := range values {
				call(name, fn, []lang.Value{a()})
				for _, b := range values {
					call(name, fn, []lang.Value{a(), b()})
					for _, c := range values {
						call(name, fn, []lang.Value{a(), b(), c()})
					}
				}
			}
		}
	}
}
