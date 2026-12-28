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
	"math"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/vedadiyan/exql/lang"
)

func semanticsContext() *DefaultContext {
	out := benchmarkContext()
	out.SetVariable("list", lang.ListValue{lang.NumberValue(1), lang.NumberValue(2), lang.NumberValue(3)})
	out.SetVariable("map", lang.MapValue{"b": lang.NumberValue(2), "a": lang.NumberValue(1)})
	out.SetVariable("raw", "text")
	out.SetVariable("number", 5)
	out.SetVariable("nested", lang.ListValue{
		lang.ListValue{lang.MapValue{"x": lang.NumberValue(1)}, lang.MapValue{"x": lang.NumberValue(2)}},
		lang.ListValue{lang.MapValue{"x": lang.NumberValue(3)}},
	})
	out.SetVariable("nan", lang.NumberValue(math.NaN()))
	return out
}

func TestSemantics(t *testing.T) {
	context := semanticsContext()
	for _, text := range []string{
		// Priority: or, and, not, comparisons.
		`true or false and false`,
		`true or true and false`,
		`not false and true`,
		`not 1 == 2`,
		`not (1 == 2)`,
		`not 1 in [2, 3]`,
		`not not true`,
		`1 not in [2, 3] and 2 in [2, 3]`,
		`not false or missing()`,
		`(true or missing()) and not (false and missing())`,
		`-1 < 1 and - 1 == -1`,
		// Order.
		`2 < 10 and '2' < '10' and '10' > 9`,
		`'apple' < 'banana' and 'b' >= 'b'`,
		`'2024-01-02' > '2024-01-01'`,
		`false < true`,
		// Equality.
		`raw == 'text' and number == 5 and number > 4`,
		`[1, 'a', [true]] == [1, 'a', [true]]`,
		`['a b'] != ['a', 'b'] and [1] != ['1'] and [1] != [1, 2]`,
		`1 != '1' and 0 != false and missing == null and missing != 0`,
		`map == map and map != users[0] and list != map`,
		`nan != nan`,
		`raw in ['text']`,
		// Elements and ranges.
		`list[0:2] == [1, 2] and list[1:] == [2, 3] and list[:2] == [1, 2]`,
		`list[-2:] == [2, 3] and list[:-1] == [1, 2] and list[-2:-1] == [2]`,
		`list[2:1] == [] and list[5:9] == [] and list[-9:9] == list`,
		`list[0 + 1:1 + 1] == [2]`,
		`list[?] == list and map[?] == [1, 2]`,
		`users[?].name == ['a', 'b'] and users[1:][?].name == ['b']`,
		`nested[0:][?].x == [[1, 2], [3]]`,
		`users['name'] == ['a', 'b'] and user['name'] == 'alice'`,
		// http.
		`http.queryParam(request, 'page') == '1' and http.queryParam(request, 'none') == null`,
		`http.query(request).page[0] == '1' and http.headers(request).Accept == ['*/*']`,
		`http.url(request).path == '/users/42' and http.url(request).forceQuery == false`,
		`http.ip(request) == '192.0.2.1'`,
	} {
		if result, err := Eval(text, context); err != nil || result != lang.BoolValue(true) {
			t.Errorf("%s: got %v, %v", text, result, err)
		}
	}
}

func TestInvalidExpressions(t *testing.T) {
	context := semanticsContext()
	for text, want := range map[string]string{
		`true && false`:        "unknown character",
		`1 == 1 ; false`:       "unknown character",
		`true # x`:             "unknown character",
		`true and 'open`:       "not closed",
		`true and "open`:       "not closed",
		`1.2.3 > 1`:            "number is invalid",
		`!true`:                "unknown character",
		`1 +`:                  "syntax error",
		`not missing()`:        `unknown function "missing"`,
		`not ip.isBlockd(raw)`: `unknown function "isBlockd"`,
		`user.missing < 5`:     "cannot compare null with",
		`'abc' > 5`:            "cannot compare",
		`'nan' <= 5`:           "cannot compare",
		`'' < 5`:               "cannot compare",
		`nan < 5`:              "cannot compare",
		`list >= 1`:            "cannot compare",
		`map[1:]`:              "range of",
		`raw[?]`:               "elements of",
		`list['a':]`:           "not a position",
		`list[missing():]`:     "unknown function",
		`list[:missing()]`:     "unknown function",
		`list[7]`:              "out of range",
		`list[true]`:           "not supported",
		`map[1]`:               "not supported",
		`raw[0]`:               "not supported",
	} {
		if result, err := Eval(text, context); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, %v, want %q", text, result, err, want)
		}
	}
}

// A range must not let a caller change the original list.
func TestRangeCapacity(t *testing.T) {
	context := semanticsContext()
	result, err := Eval(`list[:1]`, context)
	if err != nil {
		t.Fatal(err)
	}
	_ = append(result.(lang.ListValue), lang.NumberValue(9))
	if got, _ := Eval(`list`, context); !reflect.DeepEqual(got, lang.ListValue{lang.NumberValue(1), lang.NumberValue(2), lang.NumberValue(3)}) {
		t.Errorf("list was changed: %v", got)
	}
}

func TestConcurrentParse(t *testing.T) {
	var group sync.WaitGroup
	for i := 0; i < 8; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for text := range benchmarkExpressionsCopy() {
				if _, err := Parse(text); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	group.Wait()
}

func benchmarkExpressionsCopy() map[string]bool {
	out := make(map[string]bool)
	for _, text := range benchmarkExpressions {
		out[text] = true
	}
	return out
}

// No input may lead to a panic.
func FuzzEval(f *testing.F) {
	for _, text := range benchmarkExpressions {
		f.Add(text)
	}
	f.Add(`list[-1:2][?].a not in [1, "x"]`)
	context := semanticsContext()
	f.Fuzz(func(t *testing.T, text string) {
		node, err := Parse(text)
		if err != nil {
			return
		}
		for _, name := range []string{"string", "list", "map", "math", "crypt", "util", "time", "url", "json", "ip", "http"} {
			if strings.Contains(text, name) {
				return
			}
		}
		_, _ = node.Evaluate(context)
	})
}

func TestEscapes(t *testing.T) {
	ctx := NewDefaultContext(WithBuiltInLibrary())
	for text, want := range map[string]string{
		`'it\'s'`:      "it's",
		`"it\'s"`:      "it's",
		`"say \"a\""`:  `say "a"`,
		`'a\\'`:        `a\`,
		`'a\\nb'`:      `a\nb`,
		`'a\nb\rc\td'`: "a\nb\rc\td",
		`'\d+\.\w'`:    `\d+\.\w`,
		`'é\'ü'`:       "é'ü",
	} {
		got, err := Eval(text, ctx)
		if err != nil || got != lang.Value(lang.StringValue(want)) {
			t.Errorf("%s: got %q, %v", text, got, err)
		}
	}
	for _, text := range []string{`'a\'`, `'\`, `"\"`} {
		if got, err := Eval(text, ctx); err == nil {
			t.Errorf("%s: got %q", text, got)
		}
	}
}

func TestMathAndType(t *testing.T) {
	ctx := NewDefaultContext(WithBuiltInLibrary())
	for _, text := range []string{"math.max(1, 3) == 3", "math.abs(-2) + math.floor(1.5) == 3", "type.isString('a')", "not type.isNumber('a')"} {
		if got, err := Eval(text, ctx); err != nil || got != lang.Value(lang.BoolValue(true)) {
			t.Errorf("%s: got %v, %v", text, got, err)
		}
	}
}
