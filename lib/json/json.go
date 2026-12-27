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

// Package json provides the functions of the library json.
package json

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/vedadiyan/exql/lang"
	"github.com/vedadiyan/exql/lib"
)

// parse returns the function json.parse.
// Parses a JSON string into a structured value.

// parse returns the function json.parse.
// Parses a JSON string into a structured value.
func parse() (string, lang.Function) {
	name := "parse"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		str, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		var result interface{}
		err = json.Unmarshal([]byte(string(str)), &result)
		if err != nil {
			return nil, fmt.Errorf("%s: invalid JSON: %w", name, err)
		}
		return convertJSONToValue(result), nil
	}
	return name, fn
}

// sstring returns the function json.string.
// Converts data to a JSON string representation.

// sstring returns the function json.string.
// Converts data to a JSON string representation.
func sstring() (string, lang.Function) {
	name := "string"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 1 || len(args) > 2 {
			return nil, fmt.Errorf("%s: expected 1 or 2 arguments (data, pretty?)", name)
		}
		indent := ""
		if len(args) == 2 {
			pretty, err := lib.ToBool(args[1])
			if err != nil {
				return nil, fmt.Errorf("%s: pretty flag %w", name, err)
			}
			if pretty {
				indent = "  "
			}
		}
		var jsonBytes []byte
		var err error
		if indent != "" {
			jsonBytes, err = json.MarshalIndent(convertValueToJSON(args[0]), "", indent)
		} else {
			jsonBytes, err = json.Marshal(convertValueToJSON(args[0]))
		}
		if err != nil {
			return nil, fmt.Errorf("%s: marshalling failed: %w", name, err)
		}
		return lang.StringValue(string(jsonBytes)), nil
	}
	return name, fn
}

// valid returns the function json.valid.
// Checks if a string is valid JSON.

// valid returns the function json.valid.
// Checks if a string is valid JSON.
func valid() (string, lang.Function) {
	name := "valid"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		str, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		var result interface{}
		err = json.Unmarshal([]byte(string(str)), &result)
		return lang.BoolValue(err == nil), nil
	}
	return name, fn
}

// get returns the function json.get.
// Retrieves a value from JSON data using dot notation path.

// get returns the function json.get.
// Retrieves a value from JSON data using dot notation path.
func get() (string, lang.Function) {
	name := "get"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		var data interface{}
		if jsonStr, ok := args[0].(lang.StringValue); ok {
			err := json.Unmarshal([]byte(string(jsonStr)), &data)
			if err != nil {
				return nil, fmt.Errorf("%s: invalid JSON: %w", name, err)
			}
		} else {
			data = convertValueToJSON(args[0])
		}
		pathStr, err := lib.ToString(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: path %w", name, err)
		}
		path := string(pathStr)
		result := jsonGetByPath(data, path)
		return result, nil
	}
	return name, fn
}

// set returns the function json.set.
// Sets a value in JSON data using dot notation path.

// set returns the function json.set.
// Sets a value in JSON data using dot notation path.
func set() (string, lang.Function) {
	name := "set"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 3 {
			return nil, lib.ArgumentError(name, 3)
		}
		var data interface{}
		if jsonStr, ok := args[0].(lang.StringValue); ok {
			err := json.Unmarshal([]byte(string(jsonStr)), &data)
			if err != nil {
				return nil, fmt.Errorf("%s: invalid JSON: %w", name, err)
			}
		} else {
			data = convertValueToJSON(args[0])
		}
		pathStr, err := lib.ToString(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: path %w", name, err)
		}
		path := string(pathStr)
		value := convertValueToJSON(args[2])
		result := jsonSetByPath(data, path, value)
		return convertJSONToValue(result), nil
	}
	return name, fn
}

// remove returns the function json.delete.
// Removes a value from JSON data using dot notation path.

// remove returns the function json.delete.
// Removes a value from JSON data using dot notation path.
func remove() (string, lang.Function) {
	name := "delete"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		var data interface{}
		if jsonStr, ok := args[0].(lang.StringValue); ok {
			err := json.Unmarshal([]byte(string(jsonStr)), &data)
			if err != nil {
				return nil, fmt.Errorf("%s: invalid JSON: %w", name, err)
			}
		} else {
			data = convertValueToJSON(args[0])
		}
		pathStr, err := lib.ToString(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: path %w", name, err)
		}
		path := string(pathStr)
		result := jsonDeleteByPath(data, path)
		return convertJSONToValue(result), nil
	}
	return name, fn
}

// has returns the function json.has.
// Checks if a path exists in JSON data.

// has returns the function json.has.
// Checks if a path exists in JSON data.
func has() (string, lang.Function) {
	name := "has"
	_, Get := get()
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		result, err := Get(args)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.BoolValue(result != nil), nil
	}
	return name, fn
}

// keys returns the function json.keys.
// Retrieves all keys from a JSON object.

// keys returns the function json.keys.
// Retrieves all keys from a JSON object.
func keys() (string, lang.Function) {
	name := "keys"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		var data interface{}
		if jsonStr, ok := args[0].(lang.StringValue); ok {
			err := json.Unmarshal([]byte(string(jsonStr)), &data)
			if err != nil {
				return nil, fmt.Errorf("%s: invalid JSON: %w", name, err)
			}
		} else {
			data = convertValueToJSON(args[0])
		}
		switch v := data.(type) {
		case map[string]interface{}:
			keys := make(lang.ListValue, 0, len(v))
			for key := range v {
				keys = append(keys, lang.StringValue(key))
			}
			return keys, nil
		default:
			return nil, fmt.Errorf("%s: expected object, got %T", name, data)
		}
	}
	return name, fn
}

// values returns the function json.values.
// Retrieves all values from a JSON object or array.

// values returns the function json.values.
// Retrieves all values from a JSON object or array.
func values() (string, lang.Function) {
	name := "values"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		var data interface{}
		if jsonStr, ok := args[0].(lang.StringValue); ok {
			err := json.Unmarshal([]byte(string(jsonStr)), &data)
			if err != nil {
				return nil, fmt.Errorf("%s: invalid JSON: %w", name, err)
			}
		} else {
			data = convertValueToJSON(args[0])
		}
		switch v := data.(type) {
		case map[string]interface{}:
			values := make(lang.ListValue, 0, len(v))
			for _, value := range v {
				values = append(values, convertJSONToValue(value))
			}
			return values, nil
		case []interface{}:
			values := make(lang.ListValue, len(v))
			for i, value := range v {
				values[i] = convertJSONToValue(value)
			}
			return values, nil
		default:
			return nil, fmt.Errorf("%s: expected object or array, got %T", name, data)
		}
	}
	return name, fn
}

// length returns the function json.length.
// Gets the length/size of JSON data.

// length returns the function json.length.
// Gets the length/size of JSON data.
func length() (string, lang.Function) {
	name := "length"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		var data interface{}
		if jsonStr, ok := args[0].(lang.StringValue); ok {
			err := json.Unmarshal([]byte(string(jsonStr)), &data)
			if err != nil {
				return nil, fmt.Errorf("%s: invalid JSON: %w", name, err)
			}
		} else {
			data = convertValueToJSON(args[0])
		}
		switch v := data.(type) {
		case map[string]interface{}:
			return lang.NumberValue(float64(len(v))), nil
		case []interface{}:
			return lang.NumberValue(float64(len(v))), nil
		case string:
			return lang.NumberValue(float64(len(v))), nil
		default:
			return nil, fmt.Errorf("%s: cannot get length of %T", name, data)
		}
	}
	return name, fn
}

// merge returns the function json.merge.
// Merges multiple JSON objects into one (shallow merge).

// merge returns the function json.merge.
// Merges multiple JSON objects into one (shallow merge).
func merge() (string, lang.Function) {
	name := "merge"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 2 {
			return nil, fmt.Errorf("%s: expected at least 2 arguments", name)
		}
		result := make(map[string]interface{})
		for i, arg := range args {
			var data interface{}
			if jsonStr, ok := arg.(lang.StringValue); ok {
				err := json.Unmarshal([]byte(string(jsonStr)), &data)
				if err != nil {
					return nil, fmt.Errorf("%s: argument %d invalid JSON: %w", name, i+1, err)
				}
			} else {
				data = convertValueToJSON(arg)
			}
			if obj, ok := data.(map[string]interface{}); ok {
				for key, value := range obj {
					result[key] = value
				}
			} else {
				return nil, fmt.Errorf("%s: argument %d is not an object", name, i+1)
			}
		}
		return convertJSONToValue(result), nil
	}
	return name, fn
}

// ttype returns the function json.type.
// Determines the JSON type of data.

// ttype returns the function json.type.
// Determines the JSON type of data.
func ttype() (string, lang.Function) {
	name := "type"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		var data interface{}
		if jsonStr, ok := args[0].(lang.StringValue); ok {
			err := json.Unmarshal([]byte(string(jsonStr)), &data)
			if err != nil {
				return lang.StringValue("invalid"), nil
			}
		} else {
			data = convertValueToJSON(args[0])
		}
		switch data.(type) {
		case nil:
			return lang.StringValue("null"), nil
		case bool:
			return lang.StringValue("boolean"), nil
		case float64:
			return lang.StringValue("number"), nil
		case string:
			return lang.StringValue("string"), nil
		case []interface{}:
			return lang.StringValue("array"), nil
		case map[string]interface{}:
			return lang.StringValue("object"), nil
		default:
			return lang.StringValue("unknown"), nil
		}
	}
	return name, fn
}

// jsonGetByPath returns the value at a path.
func jsonGetByPath(data interface{}, path string) lang.Value {
	if path == "" {
		return convertJSONToValue(data)
	}
	parts := strings.Split(path, ".")
	current := data
	for _, part := range parts {
		switch v := current.(type) {
		case map[string]interface{}:
			current = v[part]
		case []interface{}:
			if idx, err := strconv.Atoi(part); err == nil && idx >= 0 && idx < len(v) {
				current = v[idx]
			} else {
				return nil
			}
		default:
			return nil
		}
		if current == nil {
			return nil
		}
	}
	return convertJSONToValue(current)
}

// jsonSetByPath replaces the value at a path.
func jsonSetByPath(data interface{}, path string, value interface{}) interface{} {
	if path == "" {
		return value
	}
	parts := strings.Split(path, ".")
	return jsonSetByPathParts(data, parts, value)
}

// jsonSetByPathParts replaces the value at a path that was split.
func jsonSetByPathParts(data interface{}, parts []string, value interface{}) interface{} {
	if len(parts) == 0 {
		return value
	}
	key := parts[0]
	if len(parts) == 1 {
		switch v := data.(type) {
		case map[string]interface{}:
			if v == nil {
				v = make(map[string]interface{})
			}
			v[key] = value
			return v
		case []interface{}:
			if idx, err := strconv.Atoi(key); err == nil && idx >= 0 {
				for len(v) <= idx {
					v = append(v, nil)
				}
				v[idx] = value
				return v
			}
		default:
			newObj := make(map[string]interface{})
			newObj[key] = value
			return newObj
		}
	}
	switch v := data.(type) {
	case map[string]interface{}:
		if v == nil {
			v = make(map[string]interface{})
		}
		if v[key] == nil {
			nextKey := parts[1]
			if _, err := strconv.Atoi(nextKey); err == nil {
				v[key] = make([]interface{}, 0)
			} else {
				v[key] = make(map[string]interface{})
			}
		}
		v[key] = jsonSetByPathParts(v[key], parts[1:], value)
		return v
	case []interface{}:
		if idx, err := strconv.Atoi(key); err == nil && idx >= 0 {
			for len(v) <= idx {
				v = append(v, nil)
			}
			if v[idx] == nil {
				nextKey := parts[1]
				if _, err := strconv.Atoi(nextKey); err == nil {
					v[idx] = make([]interface{}, 0)
				} else {
					v[idx] = make(map[string]interface{})
				}
			}
			v[idx] = jsonSetByPathParts(v[idx], parts[1:], value)
			return v
		}
	default:
		newObj := make(map[string]interface{})
		if len(parts) > 1 {
			nextKey := parts[1]
			if _, err := strconv.Atoi(nextKey); err == nil {
				newObj[key] = make([]interface{}, 0)
			} else {
				newObj[key] = make(map[string]interface{})
			}
			newObj[key] = jsonSetByPathParts(newObj[key], parts[1:], value)
		} else {
			newObj[key] = value
		}
		return newObj
	}
	return data
}

// jsonDeleteByPath removes the value at a path.
func jsonDeleteByPath(data interface{}, path string) interface{} {
	if path == "" {
		return nil
	}
	parts := strings.Split(path, ".")
	if len(parts) == 1 {
		key := parts[0]
		switch v := data.(type) {
		case map[string]interface{}:
			delete(v, key)
			return v
		case []interface{}:
			if idx, err := strconv.Atoi(key); err == nil && idx >= 0 && idx < len(v) {
				return append(v[:idx], v[idx+1:]...)
			}
		}
		return data
	}
	parentPath := strings.Join(parts[:len(parts)-1], ".")
	parent := jsonGetByPath(data, parentPath)
	if parent == nil {
		return data
	}
	lastKey := parts[len(parts)-1]
	parentJSON := convertValueToJSON(parent)
	switch v := parentJSON.(type) {
	case map[string]interface{}:
		delete(v, lastKey)
	case []interface{}:
		if idx, err := strconv.Atoi(lastKey); err == nil && idx >= 0 && idx < len(v) {
			parentJSON = append(v[:idx], v[idx+1:]...)
		}
	}
	return jsonSetByPath(data, parentPath, parentJSON)
}

// convertJSONToValue converts a value of encoding/json to one of the language.
func convertJSONToValue(v interface{}) lang.Value {
	switch val := v.(type) {
	case nil:
		return nil
	case bool:
		return lang.BoolValue(val)
	case float64:
		return lang.NumberValue(val)
	case string:
		return lang.StringValue(val)
	case []interface{}:
		result := make(lang.ListValue, len(val))
		for i, item := range val {
			result[i] = convertJSONToValue(item)
		}
		return result
	case map[string]interface{}:
		result := lang.MapValue{}
		for k, item := range val {
			result[k] = convertJSONToValue(item)
		}
		return result
	default:
		return nil
	}
}

// convertValueToJSON converts a value of the language to one for encoding/json.
func convertValueToJSON(v lang.Value) interface{} {
	switch val := v.(type) {
	case nil:
		return nil
	case lang.BoolValue:
		return bool(val)
	case lang.NumberValue:
		return float64(val)
	case lang.StringValue:
		return string(val)
	case lang.ListValue:
		result := make([]interface{}, len(val))
		for i, item := range val {
			result[i] = convertValueToJSON(item)
		}
		return result
	case lang.MapValue:
		result := map[string]interface{}{}
		for k, item := range val {
			result[k] = convertValueToJSON(item)
		}
		return result
	default:
		return nil
	}
}

// jsonFunctions lists the functions of this library.
var jsonFunctions = []func() (string, lang.Function){
	parse,
	sstring,
	valid,
	get,
	set,
	remove,
	has,
	keys,
	values,
	length,
	merge,
	ttype,
}

// Export returns the functions of this library by their names.
func Export() map[string]lang.Function {
	out := make(map[string]lang.Function)
	for _, value := range jsonFunctions {
		name, fn := value()
		out[name] = fn
	}
	return out
}
