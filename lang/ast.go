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

// Package lang contains the parser and the evaluation of expressions.
package lang

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type (
	// Value is the result of an expression. It is nil for null.
	Value interface{}
	// BoolValue is a boolean.
	BoolValue bool
	// StringValue is a text.
	StringValue string
	// NumberValue is a number.
	NumberValue float64
	// ListValue is a list.
	ListValue []Value
	// MapValue is a map with texts as keys.
	MapValue map[string]Value
	// EachValue is the result of an EachNode that is evaluated on its own.
	EachValue Value
	// ExprNode is a part of an expression.
	ExprNode interface {
		// Evaluate returns the value for the variables and functions in ctx.
		Evaluate(ctx Context) (Value, error)
	}
	// Context provides variables and functions.
	Context interface {
		// GetVariable returns a variable, or nil. A Context as the value is a library.
		GetVariable(name string) Value
		// GetFunction returns a function, or nil.
		GetFunction(name string) Function
	}
	// Function is a function that expressions can call.
	Function func(args []Value) (Value, error)
	// BinaryOpNode is an operator with two operands.
	BinaryOpNode struct {
		// Left and Right are the operands.
		Left, Right ExprNode
		// Operator is the operator, such as "+" or "and".
		Operator string
	}
	// UnaryOpNode is an operator with one operand.
	UnaryOpNode struct {
		// Operand is the operand.
		Operand ExprNode
		// Operator is "not" or "-".
		Operator string
	}
	// LiteralNode is a value in the expression.
	LiteralNode struct {
		// Value is the value.
		Value Value
	}
	// VariableNode is a variable or a library.
	VariableNode struct {
		// Name is the name.
		Name string
	}
	// FieldAccessNode is a field of a map, or of every map in a list.
	FieldAccessNode struct {
		// Object is the map or the list.
		Object ExprNode
		// Field is the name of the field.
		Field string
	}
	// IndexAccessNode is an element of a list or a map, or several ones.
	IndexAccessNode struct {
		// Object is the list or the map.
		Object ExprNode
		// Index is a position, a key, an EachNode or a RangeNode.
		Index ExprNode
	}
	// FunctionCallNode is a call of a function.
	FunctionCallNode struct {
		// Namespace is the library, or nil.
		Namespace ExprNode
		// Name is the name of the function.
		Name string
		// Args lists the arguments.
		Args []ExprNode
	}
	// ListNode is a list in the expression.
	ListNode struct {
		// Elements lists the elements.
		Elements []ExprNode
	}
	// EachNode is the index [?], which stands for all elements.
	EachNode struct{}
	// RangeNode is the index [begin:end].
	RangeNode struct {
		// Begin is the first position. It is a NumberValue or an ExprNode.
		Begin Value
		// End is the position after the last one, or nil for the end of the list.
		End Value
	}
)

// Evaluate applies the operator. The right operand of "and" and "or" is only evaluated if it matters.
func (n *BinaryOpNode) Evaluate(ctx Context) (Value, error) {
	left, err := n.Left.Evaluate(ctx)
	if err != nil {
		return nil, err
	}
	// The right side of "and" and "or" is only evaluated if it matters.
	if n.Operator == "and" && !ToBool(left) {
		return BoolValue(false), nil
	}
	if n.Operator == "or" && ToBool(left) {
		return BoolValue(true), nil
	}
	right, err := n.Right.Evaluate(ctx)
	if err != nil {
		return nil, err
	}

	switch n.Operator {
	case "and", "or":
		return BoolValue(ToBool(right)), nil
	case "=", "==":
		return BoolValue(equal(left, right)), nil
	case "!=":
		return BoolValue(!equal(left, right)), nil
	case "<":
		order, err := compare(left, right)
		if err != nil {
			return nil, err
		}
		return BoolValue(order < 0), nil
	case "<=":
		order, err := compare(left, right)
		if err != nil {
			return nil, err
		}
		return BoolValue(order <= 0), nil
	case ">":
		order, err := compare(left, right)
		if err != nil {
			return nil, err
		}
		return BoolValue(order > 0), nil
	case ">=":
		order, err := compare(left, right)
		if err != nil {
			return nil, err
		}
		return BoolValue(order >= 0), nil
	case "in":
		return BoolValue(contains(right, left)), nil
	case "not in":
		return BoolValue(!contains(right, left)), nil
	case "+":
		return NumberValue(ToNumber(left) + ToNumber(right)), nil
	case "-":
		return NumberValue(ToNumber(left) - ToNumber(right)), nil
	case "*":
		return NumberValue(ToNumber(left) * ToNumber(right)), nil
	case "/":
		return NumberValue(ToNumber(left) / ToNumber(right)), nil
	}
	return nil, fmt.Errorf("expectation failed: %s not supported", n.Operator)
}

// Evaluate applies the operator.
func (n *UnaryOpNode) Evaluate(ctx Context) (Value, error) {
	operand, err := n.Operand.Evaluate(ctx)
	if err != nil {
		return nil, err
	}
	switch n.Operator {
	case "not":
		return BoolValue(!ToBool(operand)), nil
	case "-":
		return NumberValue(-ToNumber(operand)), nil
	}
	return nil, fmt.Errorf("expectation failed: %s not supported", n.Operator)
}

// Evaluate returns the value.
func (n *LiteralNode) Evaluate(ctx Context) (Value, error) {
	return n.Value, nil
}

// Evaluate returns the variable.
func (n *VariableNode) Evaluate(ctx Context) (Value, error) {
	return ctx.GetVariable(n.Name), nil
}

// Evaluate returns the field.
func (n *FieldAccessNode) Evaluate(ctx Context) (Value, error) {
	obj, err := n.Object.Evaluate(ctx)
	if err != nil {
		return nil, err
	}
	return n.evaluate(obj), nil
}

// evaluate returns the field of obj.
func (n *FieldAccessNode) evaluate(obj Value) Value {
	switch obj := obj.(type) {
	case ListValue:
		{
			values := make(ListValue, 0)
			for _, i := range obj {
				values = append(values, n.evaluate(i))
			}
			return values
		}
	case MapValue:
		{
			return obj[n.Field]
		}
	default:
		{
			return nil
		}
	}
}

// Evaluate returns the element or the elements.
func (n *IndexAccessNode) Evaluate(ctx Context) (Value, error) {
	obj, err := n.Object.Evaluate(ctx)
	if err != nil {
		return nil, err
	}

	switch index := n.Index.(type) {
	case *EachNode:
		return each(obj)
	case *RangeNode:
		return index.slice(ctx, obj)
	}

	index, err := n.Index.Evaluate(ctx)
	if err != nil {
		return nil, err
	}

	switch obj := obj.(type) {
	case MapValue:
		{
			if strIndex, ok := index.(StringValue); ok {
				return obj[string(strIndex)], nil
			}
			return nil, fmt.Errorf("expectation failed: %T not supported", index)
		}
	case ListValue:
		{
			switch index := normalize(index).(type) {
			case NumberValue:
				{
					idx := int(index)
					if idx >= 0 && idx < len(obj) {
						return obj[idx], nil
					}
					return nil, fmt.Errorf("expectation failed: index %d is out of range", idx)
				}
			case StringValue:
				{
					return (&FieldAccessNode{Field: string(index)}).evaluate(obj), nil
				}
			default:
				{
					return nil, fmt.Errorf("expectation failed: %T not supported", index)
				}
			}
		}
	default:
		{
			return nil, fmt.Errorf("expectation failed: %T not supported", obj)
		}
	}
}

// Evaluate calls the function. A function that does not exist is an error.
func (n *FunctionCallNode) Evaluate(ctx Context) (Value, error) {
	namespace := ctx
	if n.Namespace != nil {
		value, err := n.Namespace.Evaluate(ctx)
		if err != nil {
			return nil, err
		}
		n, ok := value.(Context)
		if !ok {
			return nil, fmt.Errorf("unexpected identifier %v", value)
		}
		namespace = n
	}
	fn := namespace.GetFunction(n.Name)
	if fn == nil {
		return nil, fmt.Errorf("unknown function %q", n.Name)
	}

	args := make([]Value, len(n.Args))
	for i, arg := range n.Args {
		val, err := arg.Evaluate(ctx)
		if err != nil {
			return nil, err
		}
		args[i] = val
	}

	return fn(args)
}

// Evaluate returns the list.
func (n *ListNode) Evaluate(ctx Context) (Value, error) {
	elements := make([]Value, len(n.Elements))
	for i, elem := range n.Elements {
		val, err := elem.Evaluate(ctx)
		if err != nil {
			return nil, err
		}
		elements[i] = val
	}
	return ListValue(elements), nil
}

// Evaluate returns a value without a meaning. IndexAccessNode handles the node itself.
func (n *EachNode) Evaluate(ctx Context) (Value, error) {
	return EachValue(0), nil
}

// Evaluate returns a value without a meaning. IndexAccessNode handles the node itself.
func (n *RangeNode) Evaluate(ctx Context) (Value, error) {
	return EachValue(0), nil
}

// slice returns the elements from Begin up to End, which is not included. A nil End
// means the end of the list. Negative positions are counted from the end.
func (n *RangeNode) slice(ctx Context, obj Value) (Value, error) {
	list, ok := obj.(ListValue)
	if !ok {
		return nil, fmt.Errorf("expectation failed: range of %T not supported", obj)
	}
	begin, err := position(ctx, n.Begin, len(list))
	if err != nil {
		return nil, err
	}
	end := len(list)
	if n.End != nil {
		if end, err = position(ctx, n.End, len(list)); err != nil {
			return nil, err
		}
	}
	if begin >= end {
		return ListValue{}, nil
	}
	return list[begin:end:end], nil
}

// position returns a limit of a range as an index between 0 and length.
func position(ctx Context, value Value, length int) (int, error) {
	if node, ok := value.(ExprNode); ok {
		result, err := node.Evaluate(ctx)
		if err != nil {
			return 0, err
		}
		value = result
	}
	number, ok := value.(NumberValue)
	if !ok {
		return 0, fmt.Errorf("expectation failed: %T is not a position", value)
	}
	if number < 0 {
		number += NumberValue(length)
	}
	return int(max(0, min(number, NumberValue(length)))), nil
}

// each returns all elements of a list, or all values of a map in the order of their
// keys.
func each(obj Value) (Value, error) {
	switch obj := obj.(type) {
	case ListValue:
		return obj, nil
	case MapValue:
		keys := make([]string, 0, len(obj))
		for key := range obj {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		values := make(ListValue, len(keys))
		for i, key := range keys {
			values[i] = obj[key]
		}
		return values, nil
	default:
		return nil, fmt.Errorf("expectation failed: elements of %T not supported", obj)
	}
}

// ToBool returns a value as a boolean. Zero, an empty text and null are false.
func ToBool(v Value) bool {
	switch val := v.(type) {
	case BoolValue:
		return bool(val)
	case NumberValue:
		return val != 0
	case StringValue:
		return val != ""
	default:
		return v != nil
	}
}

// ToNumber returns a value as a number, or 0 if it is none.
func ToNumber(v Value) float64 {
	switch val := v.(type) {
	case NumberValue:
		return float64(val)
	case StringValue:
		if f, err := strconv.ParseFloat(string(val), 64); err == nil {
			return f
		}
	case BoolValue:
		if val {
			return 1
		}
		return 0
	}
	return 0
}

// equal returns whether two values have the same type and content. Values of Go, such
// as a string, are treated like the ones of this package.
func equal(a, b Value) bool {
	switch a := normalize(a).(type) {
	case nil:
		return b == nil
	case StringValue:
		b, ok := normalize(b).(StringValue)
		return ok && a == b
	case NumberValue:
		b, ok := normalize(b).(NumberValue)
		return ok && a == b
	case BoolValue:
		b, ok := normalize(b).(BoolValue)
		return ok && a == b
	case ListValue:
		b, ok := b.(ListValue)
		if !ok || len(a) != len(b) {
			return false
		}
		for i := range a {
			if !equal(a[i], b[i]) {
				return false
			}
		}
		return true
	case MapValue:
		b, ok := b.(MapValue)
		if !ok || len(a) != len(b) {
			return false
		}
		for key, value := range a {
			other, ok := b[key]
			if !ok || !equal(value, other) {
				return false
			}
		}
		return true
	default:
		return fmt.Sprintf("%T %v", a, a) == fmt.Sprintf("%T %v", b, b)
	}
}

// normalize converts a value of Go to the type of this package.
func normalize(value Value) Value {
	switch v := value.(type) {
	case string:
		return StringValue(v)
	case bool:
		return BoolValue(v)
	case int:
		return NumberValue(v)
	case int64:
		return NumberValue(v)
	case float64:
		return NumberValue(v)
	default:
		return value
	}
}

// compare returns -1, 0 or 1. Two values are compared as numbers if both are numbers,
// and as texts if both are texts. Everything else has no order, so it is an error.
func compare(a, b Value) (int, error) {
	if a, ok := a.(NumberValue); ok {
		if b, ok := b.(NumberValue); ok {
			switch {
			case a < b:
				return -1, nil
			case a > b:
				return 1, nil
			case a == b:
				return 0, nil
			}
		}
	}
	aNum, aOk := number(a)
	bNum, bOk := number(b)
	if aOk && bOk {
		switch {
		case aNum < bNum:
			return -1, nil
		case aNum > bNum:
			return 1, nil
		default:
			return 0, nil
		}
	}
	aText, aOk := normalize(a).(StringValue)
	bText, bOk := normalize(b).(StringValue)
	if aOk && bOk {
		return strings.Compare(string(aText), string(bText)), nil
	}
	return 0, fmt.Errorf("cannot compare %s with %s", typeName(a), typeName(b))
}

// number returns a value as a number if it is one. A text can contain a number.
func number(value Value) (float64, bool) {
	switch value := value.(type) {
	case NumberValue:
		return float64(value), value == value
	case BoolValue:
		if value {
			return 1, true
		}
		return 0, true
	case StringValue:
		if value == "" || (value[0] < '0' || value[0] > '9') && value[0] != '-' && value[0] != '+' && value[0] != '.' {
			return 0, false
		}
		out, err := strconv.ParseFloat(string(value), 64)
		return out, err == nil && out == out
	case string, bool, int, int64, float64:
		return number(normalize(value))
	default:
		return 0, false
	}
}

// typeName returns the type of a value for messages.
func typeName(value Value) string {
	if value == nil {
		return "null"
	}
	return fmt.Sprintf("%T", value)
}

// contains returns whether a list contains an equal value.
func contains(container, item Value) bool {
	if listVal, ok := container.(ListValue); ok {
		for _, elem := range listVal {
			if equal(elem, item) {
				return true
			}
		}
	}
	return false
}
