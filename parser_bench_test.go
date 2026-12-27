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
	nethttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/vedadiyan/exql/lang"
	"github.com/vedadiyan/exql/lib/http"
)

// benchmarkExpressions are typical expressions.
var benchmarkExpressions = map[string]string{
	"Logic":      `user.active and user.age > 18`,
	"Rule":       `(user.active or user.name == 'root') and (user.age >= 18 and user.name in ['alice', 'bob'])`,
	"Equal":      `user.name == 'alice'`,
	"NotEqual":   `user.name != 'bob'`,
	"In":         `'write' in user.permissions`,
	"NotIn":      `'admin' not in user.permissions`,
	"Not":        `not (user.age < 18)`,
	"Arithmetic": `(user.age + 5) * 2 > 40`,
	"Function":   `string.upper(user.name) == 'ALICE'`,
	"Each":       `users[?].name`,
	"Index":      `users[1].name == 'b'`,
	"IP":         `http.ip(request)`,
	"QueryParam": `http.queryParam(request, 'page')`,
	"Headers":    `http.headers(request)`,
	"Cookie":     `http.cookie(request, 'c')`,
	"URL":        `http.url(request)`,
}

func benchmarkContext() *DefaultContext {
	out := NewDefaultContext(WithBuiltInLibrary())
	request := httptest.NewRequest("GET", "http://example.com/users/42?page=1&size=2", nil)
	request.Header = nethttp.Header{"Accept": {"*/*"}, "User-Agent": {"test"}, "Cookie": {"a=b; c=d"}}
	out.SetVariable("request", http.New(request))
	out.SetVariable("user", lang.MapValue{
		"active": lang.BoolValue(true), "age": lang.NumberValue(30), "name": lang.StringValue("alice"),
		"permissions": lang.ListValue{lang.StringValue("read"), lang.StringValue("write")},
	})
	out.SetVariable("users", lang.ListValue{lang.MapValue{"name": lang.StringValue("a")}, lang.MapValue{"name": lang.StringValue("b")}})
	return out
}

func BenchmarkParse(b *testing.B) {
	for name, text := range benchmarkExpressions {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := Parse(text); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkEvaluate(b *testing.B) {
	context := benchmarkContext()
	for name, text := range benchmarkExpressions {
		b.Run(name, func(b *testing.B) {
			node, err := Parse(text)
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := node.Evaluate(context); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
