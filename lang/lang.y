%{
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
package lang

%}

%union {
    expr     ExprNode
    exprList []ExprNode
    str      string
    num      float64
    boolean  bool
}

%token <str> IDENTIFIER STRING DSTRING
%token <num> NUMBER
%token <boolean> BOOLEAN

%token AND OR NOT IN
%token EQ NE LT LE GT GE
%token LPAREN RPAREN LBRACKET RBRACKET
%token DOT COMMA QUOTE DQUOTE COLON
%token QMARK

%type <expr> expr and_expr not_expr equality_expr relational_expr additive_expr multiplicative_expr unary_expr primary_expr
%type <expr> field_access function_call list_literal
%type <exprList> argument_list expression_list

%%

program: expr { yylex.(*yyLex).result = $1 }

expr: expr OR and_expr {
        $$ = &BinaryOpNode{Left: $1, Right: $3, Operator: "or"}
    }
    | and_expr { $$ = $1 }

and_expr: and_expr AND not_expr {
        $$ = &BinaryOpNode{Left: $1, Right: $3, Operator: "and"}
    }
    | not_expr { $$ = $1 }

not_expr: NOT not_expr {
        $$ = &UnaryOpNode{Operand: $2, Operator: "not"}
    }
    | equality_expr { $$ = $1 }

equality_expr: equality_expr EQ relational_expr {
        $$ = &BinaryOpNode{Left: $1, Right: $3, Operator: "="}
    }
    | equality_expr NE relational_expr {
        $$ = &BinaryOpNode{Left: $1, Right: $3, Operator: "!="}
    }
    | relational_expr { $$ = $1 }

relational_expr: relational_expr LT additive_expr {
        $$ = &BinaryOpNode{Left: $1, Right: $3, Operator: "<"}
    }
    | relational_expr LE additive_expr {
        $$ = &BinaryOpNode{Left: $1, Right: $3, Operator: "<="}
    }
    | relational_expr GT additive_expr {
        $$ = &BinaryOpNode{Left: $1, Right: $3, Operator: ">"}
    }
    | relational_expr GE additive_expr {
        $$ = &BinaryOpNode{Left: $1, Right: $3, Operator: ">="}
    }
    | relational_expr IN additive_expr {
        $$ = &BinaryOpNode{Left: $1, Right: $3, Operator: "in"}
    }
    | relational_expr NOT IN additive_expr {
        $$ = &BinaryOpNode{Left: $1, Right: $4, Operator: "not in"}
    }
    | additive_expr { $$ = $1 }

additive_expr: additive_expr '+' multiplicative_expr {
        $$ = &BinaryOpNode{Left: $1, Right: $3, Operator: "+"}
    }
    | additive_expr '-' multiplicative_expr {
        $$ = &BinaryOpNode{Left: $1, Right: $3, Operator: "-"}
    }
    | multiplicative_expr { $$ = $1 }

multiplicative_expr: multiplicative_expr '*' unary_expr {
        $$ = &BinaryOpNode{Left: $1, Right: $3, Operator: "*"}
    }
    | multiplicative_expr '/' unary_expr {
        $$ = &BinaryOpNode{Left: $1, Right: $3, Operator: "/"}
    }
    | unary_expr { $$ = $1 }

unary_expr: '-' unary_expr {
        $$ = &UnaryOpNode{Operand: $2, Operator: "-"}
    }
    | primary_expr { $$ = $1 }

primary_expr: IDENTIFIER { 
        $$ = &VariableNode{Name: $1}
    }
    | NUMBER {
        $$ = &LiteralNode{Value: NumberValue($1)}
    }
    | STRING {
        $$ = &LiteralNode{Value: StringValue($1)}
    }
    | DSTRING {
        $$ = &LiteralNode{Value: StringValue($1)}
    }
    | BOOLEAN {
        $$ = &LiteralNode{Value: BoolValue($1)}
    }
    | LPAREN expr RPAREN {
        $$ = $2
    }
    | field_access { $$ = $1 }
    | function_call { $$ = $1 }
    | list_literal { $$ = $1 }

field_access: primary_expr DOT IDENTIFIER {
        $$ = &FieldAccessNode{Object: $1, Field: $3}
    }
    | primary_expr LBRACKET expr RBRACKET {
        $$ = &IndexAccessNode{Object: $1, Index: $3}
    }
    | primary_expr LBRACKET QMARK RBRACKET {
        $$ = &IndexAccessNode{Object: $1, Index: &EachNode{}}
    }
    | primary_expr LBRACKET expr COLON expr RBRACKET {
        $$ = &IndexAccessNode{Object: $1, Index: &RangeNode{ Begin: $3, End: $5}}
    }
    | primary_expr LBRACKET COLON expr RBRACKET {
        $$ = &IndexAccessNode{Object: $1, Index: &RangeNode{ Begin: NumberValue(0), End: $4}}
    }
    | primary_expr LBRACKET expr COLON RBRACKET {
        $$ = &IndexAccessNode{Object: $1, Index: &RangeNode{ Begin: $3, End: nil}}
    }

function_call: IDENTIFIER LPAREN argument_list RPAREN {
        $$ = &FunctionCallNode{Name: $1, Args: $3}
    }
    | IDENTIFIER LPAREN RPAREN {
        $$ = &FunctionCallNode{Name: $1, Args: []ExprNode{}}
    }
    | primary_expr DOT IDENTIFIER LPAREN RPAREN {
        $$ = &FunctionCallNode{Namespace: $1, Name: $3, Args: []ExprNode{}}
    }
    | primary_expr DOT IDENTIFIER LPAREN argument_list RPAREN {
        $$ = &FunctionCallNode{Namespace: $1, Name: $3, Args: $5}
    }

list_literal: LBRACKET expression_list RBRACKET {
        $$ = &ListNode{Elements: $2}
    }
    | LBRACKET RBRACKET {
        $$ = &ListNode{Elements: []ExprNode{}}
    }

argument_list: expr {
        $$ = []ExprNode{$1}
    }
    | argument_list COMMA expr {
        $$ = append($1, $3)
    }

expression_list: expr {
        $$ = []ExprNode{$1}
    }
    | expression_list COMMA expr {
        $$ = append($1, $3)
    }

%%

func init() {
	// This is set once, because expressions can be parsed at the same time.
	yyErrorVerbose = true
}

// ParseExpression returns the tree of an expression.
func ParseExpression(input string) (ExprNode, error) {
	lexer := &yyLex{input: input}
	yyParse(lexer)
	if lexer.error != nil {
		return nil, lexer.error
	}
	return lexer.result, nil
}
