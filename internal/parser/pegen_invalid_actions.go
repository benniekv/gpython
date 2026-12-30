// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file holds the Go ports of the C error actions of the invalid_* rules
// in Grammar/python.gram.  Each action is keyed by the action name the Go
// backend emits (Rule + alternative index) and raises the same message and
// range CPython 3.15.2 raises through the RAISE_SYNTAX_ERROR* macros.  An
// action that CPython lets return NULL (a conditional error that does not
// apply) returns nil without setting an error, which the generated parser
// treats as a failed alternative.

import (
	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
)

// runPegenInvalidAction dispatches a ported invalid_* action.  It reports
// whether key belongs to an invalid_* rule.
func runPegenInvalidAction(key string, p *pegenrt.Parser, args []any) (any, bool) {
	switch key {
	case "InvalidArguments0":
		return actRaiseSyntaxErrorStartingFrom(p, actArg(args, 1), "iterable argument unpacking follows keyword argument unpacking"), true
	case "InvalidArguments1":
		return actRaiseSyntaxErrorRange(p, actArg(args, 0), actLastCompItem(actArg(args, 1)), "Generator expression must be parenthesized"), true
	case "InvalidArguments2":
		return actRaiseSyntaxErrorRange(p, actArg(args, 0), actArg(args, 1), "invalid syntax. Maybe you meant '==' or ':=' instead of '='?"), true
	case "InvalidArguments3":
		return actRaiseSyntaxErrorRange(p, actArg(args, 1), actArg(args, 2), "expected argument value expression"), true
	case "InvalidArguments4":
		return actNonparenGenexpInCall(p, actArg(args, 0), actArg(args, 1)), true
	case "InvalidArguments5":
		return actRaiseSyntaxErrorRange(p, actArg(args, 2), actLastCompItem(actArg(args, 3)), "Generator expression must be parenthesized"), true
	case "InvalidArguments6":
		return actArgumentsParsingError(p, actArg(args, 0)), true

	case "InvalidKwarg0":
		return actRaiseSyntaxErrorRange(p, actArg(args, 0), actArg(args, 1), "cannot assign to "+actToken(args, 0).Text), true
	case "InvalidKwarg1":
		return actRaiseSyntaxErrorRange(p, actArg(args, 0), actArg(args, 1), "invalid syntax. Maybe you meant '==' or ':=' instead of '='?"), true
	case "InvalidKwarg2":
		return actRaiseSyntaxErrorRange(p, actArg(args, 0), actArg(args, 1), "expression cannot contain assignment, perhaps you meant \"==\"?"), true
	case "InvalidKwarg3":
		return actRaiseSyntaxErrorRange(p, actArg(args, 0), actArg(args, 3), "cannot assign to keyword argument unpacking"), true

	case "InvalidLegacyExpression0":
		a := actArg(args, 0)
		if !actCheckLegacyStmt(a) {
			return nil, true
		}
		name := actNameText(a)
		return actRaiseSyntaxErrorRange(p, a, actArg(args, 1),
			"Missing parentheses in call to '"+name+"'. Did you mean "+name+"(...)?"), true

	case "InvalidTypeParam0":
		msg := "cannot use bound with TypeVarTuple"
		if _, ok := actArg(args, 3).(*ast.Tuple); ok {
			msg = "cannot use constraints with TypeVarTuple"
		}
		return actRaiseSyntaxErrorStartingFrom(p, actArg(args, 2), msg), true
	case "InvalidTypeParam1":
		msg := "cannot use bound with ParamSpec"
		if _, ok := actArg(args, 3).(*ast.Tuple); ok {
			msg = "cannot use constraints with ParamSpec"
		}
		return actRaiseSyntaxErrorStartingFrom(p, actArg(args, 2), msg), true

	case "InvalidExpression0":
		return actRaiseSyntaxErrorRange(p, actFirstItem(actArg(args, 1)), actLastItem(actArg(args, 1)),
			"invalid syntax. Is this intended to be part of the string?"), true
	case "InvalidExpression1":
		return actRaiseMissingComma(p, actArg(args, 0), actArg(args, 1)), true
	case "InvalidExpression2":
		return actRaiseSyntaxErrorRange(p, actArg(args, 0), actArg(args, 2), "expected 'else' after 'if' expression"), true
	case "InvalidExpression3":
		return actRaiseSyntaxErrorNext(p, "expected expression after 'else', but statement is given"), true
	case "InvalidExpression4":
		return actRaiseSyntaxErrorAt(p, actArg(args, 0), "expected expression before 'if', but statement is given"), true
	case "InvalidExpression5":
		return actRaiseSyntaxErrorRange(p, actArg(args, 0), actArg(args, 2),
			"f-string: lambda expressions are not allowed without parentheses"), true
	case "InvalidExpression6":
		return actRaiseSyntaxErrorRange(p, actArg(args, 0), actArg(args, 2),
			"t-string: lambda expressions are not allowed without parentheses"), true

	case "InvalidIfExpression0":
		return actRaiseSyntaxErrorAt(p, actArg(args, 4), "cannot unpack only part of a conditional expression"), true
	case "InvalidIfExpression1":
		return actRaiseSyntaxErrorAt(p, actArg(args, 4), "cannot use dict unpacking on only part of a conditional expression"), true

	case "InvalidNamedExpression0":
		a := actArg(args, 0)
		return actRaiseSyntaxErrorAt(p, a, "cannot use assignment expressions with "+actGetExprName(a)), true
	case "InvalidNamedExpression1":
		return actRaiseSyntaxErrorRange(p, actArg(args, 0), actArg(args, 2), "invalid syntax. Maybe you meant '==' or ':=' instead of '='?"), true
	case "InvalidNamedExpression2":
		a := actArg(args, 0)
		return actRaiseSyntaxErrorAt(p, a, "cannot assign to "+actGetExprName(a)+" here. Maybe you meant '==' instead of '='?"), true

	case "InvalidAssignment0":
		a := actArg(args, 0)
		return actRaiseSyntaxErrorAt(p, a, "only single target (not "+actGetExprName(a)+") can be annotated"), true
	case "InvalidAssignment1":
		return actRaiseSyntaxErrorAt(p, actArg(args, 0), "only single target (not tuple) can be annotated"), true
	case "InvalidAssignment2":
		return actRaiseSyntaxErrorAt(p, actArg(args, 0), "illegal target for annotation"), true
	case "InvalidAssignment3":
		return actRaiseInvalidTarget(p, actStarTargets, actArg(args, 1)), true
	case "InvalidAssignment4":
		return actRaiseSyntaxErrorAt(p, actArg(args, 1), "assignment to yield expression not possible"), true
	case "InvalidAssignment5":
		a := actArg(args, 0)
		return actRaiseSyntaxErrorAt(p, a, "'"+actGetExprName(a)+"' is an illegal expression for augmented assignment"), true

	case "InvalidRaiseStmt0":
		return actRaiseSyntaxErrorRange(p, actArg(args, 0), actArg(args, 1),
			"did you forget an expression between 'raise' and 'from'?"), true
	case "InvalidRaiseStmt1":
		return actRaiseSyntaxErrorAt(p, actArg(args, 2), "did you forget an expression after 'from'?"), true

	case "InvalidDelStmt0":
		return actRaiseInvalidTarget(p, actDelTargets, actArg(args, 1)), true

	case "InvalidAssertStmt0":
		a := actArg(args, 1)
		return actRaiseSyntaxErrorRange(p, a, actArg(args, 3),
			"cannot assign to "+actGetExprName(a)+" here. Maybe you meant '==' instead of '='?"), true
	case "InvalidAssertStmt1":
		a := actArg(args, 3)
		return actRaiseSyntaxErrorRange(p, a, actArg(args, 5),
			"cannot assign to "+actGetExprName(a)+" here. Maybe you meant '==' instead of '='?"), true
	case "InvalidAssertStmt2":
		return actRaiseSyntaxErrorRange(p, actArg(args, 1), actArg(args, 3), "cannot use named expression without parentheses here"), true
	case "InvalidAssertStmt3":
		return actRaiseSyntaxErrorRange(p, actArg(args, 3), actArg(args, 5), "cannot use named expression without parentheses here"), true

	case "InvalidBlock0":
		return actRaiseIndentationError(p, "expected an indented block"), true

	case "InvalidComprehension0":
		return actRaiseSyntaxErrorRange(p, actArg(args, 1), actArg(args, 2), "cannot use dict unpacking in list comprehension"), true
	case "InvalidComprehension1":
		return actRaiseSyntaxErrorRange(p, actArg(args, 1), actArg(args, 2), "cannot use dict unpacking in generator expression"), true
	case "InvalidComprehension2":
		return actRaiseSyntaxErrorRange(p, actArg(args, 1), actLastItem(actArg(args, 3)),
			"did you forget parentheses around the comprehension target?"), true
	case "InvalidComprehension3":
		return actRaiseSyntaxErrorRange(p, actArg(args, 1), actArg(args, 2),
			"did you forget parentheses around the comprehension target?"), true

	case "InvalidParameters0":
		return actRaiseSyntaxErrorAt(p, actArg(args, 0), "at least one parameter must precede /"), true
	case "InvalidParameters1":
		return actRaiseSyntaxErrorAt(p, actArg(args, 2), "/ may appear only once"), true
	case "InvalidParameters2":
		return actRaiseSyntaxErrorAt(p, actArg(args, 3), "parameter without a default follows parameter with a default"), true
	case "InvalidParameters3":
		return actRaiseSyntaxErrorRange(p, actArg(args, 1), actArg(args, 4), "Function parameters cannot be parenthesized"), true
	case "InvalidParameters4":
		return actRaiseSyntaxErrorAt(p, actArg(args, 5), "/ must be ahead of *"), true
	case "InvalidParameters5":
		return actRaiseSyntaxErrorAt(p, actArg(args, 2), "expected comma between / and *"), true

	case "InvalidDefault0":
		return actRaiseSyntaxErrorAt(p, actArg(args, 0), "expected default value expression"), true

	case "InvalidStarEtc0":
		return actRaiseSyntaxErrorAt(p, actArg(args, 0), "named parameters must follow bare *"), true
	case "InvalidStarEtc1":
		return actRaiseSyntaxError(p, "bare * has associated type comment"), true
	case "InvalidStarEtc2":
		return actRaiseSyntaxErrorAt(p, actArg(args, 2), "var-positional parameter cannot have default value"), true
	case "InvalidStarEtc3":
		return actRaiseSyntaxErrorAt(p, actArg(args, 3), "* may appear only once"), true

	case "InvalidKwds0":
		return actRaiseSyntaxErrorAt(p, actArg(args, 2), "var-keyword parameter cannot have default value"), true
	case "InvalidKwds1":
		return actRaiseSyntaxErrorAt(p, actArg(args, 3), "parameters cannot follow var-keyword parameter"), true
	case "InvalidKwds2":
		return actRaiseSyntaxErrorAt(p, actArg(args, 3), "parameters cannot follow var-keyword parameter"), true

	case "InvalidParametersHelper0":
		return []any{actArg(args, 0)}, true

	case "InvalidLambdaParameters0":
		return actRaiseSyntaxErrorAt(p, actArg(args, 0), "at least one parameter must precede /"), true
	case "InvalidLambdaParameters1":
		return actRaiseSyntaxErrorAt(p, actArg(args, 2), "/ may appear only once"), true
	case "InvalidLambdaParameters2":
		return actRaiseSyntaxErrorAt(p, actArg(args, 3), "parameter without a default follows parameter with a default"), true
	case "InvalidLambdaParameters3":
		return actRaiseSyntaxErrorRange(p, actArg(args, 1), actArg(args, 4), "Lambda expression parameters cannot be parenthesized"), true
	case "InvalidLambdaParameters4":
		return actRaiseSyntaxErrorAt(p, actArg(args, 5), "/ must be ahead of *"), true
	case "InvalidLambdaParameters5":
		return actRaiseSyntaxErrorAt(p, actArg(args, 2), "expected comma between / and *"), true
	case "InvalidLambdaParametersHelper0":
		return []any{actArg(args, 0)}, true

	case "InvalidLambdaStarEtc0":
		return actRaiseSyntaxError(p, "named parameters must follow bare *"), true
	case "InvalidLambdaStarEtc1":
		return actRaiseSyntaxErrorAt(p, actArg(args, 2), "var-positional parameter cannot have default value"), true
	case "InvalidLambdaStarEtc2":
		return actRaiseSyntaxErrorAt(p, actArg(args, 3), "* may appear only once"), true
	case "InvalidLambdaKwds0":
		return actRaiseSyntaxErrorAt(p, actArg(args, 2), "var-keyword parameter cannot have default value"), true
	case "InvalidLambdaKwds1":
		return actRaiseSyntaxErrorAt(p, actArg(args, 3), "parameters cannot follow var-keyword parameter"), true
	case "InvalidLambdaKwds2":
		return actRaiseSyntaxErrorAt(p, actArg(args, 3), "parameters cannot follow var-keyword parameter"), true

	case "InvalidDoubleTypeComments0":
		return actRaiseSyntaxError(p, "Cannot have two type comments on def"), true

	case "InvalidWithItem0":
		return actRaiseInvalidTarget(p, actStarTargets, actArg(args, 2)), true

	case "InvalidForIfClause0":
		return actRaiseSyntaxError(p, "'in' expected after for-loop variables"), true
	case "InvalidForTarget0":
		return actRaiseInvalidTarget(p, actForTargets, actArg(args, 2)), true

	case "InvalidGroup0":
		return actRaiseSyntaxErrorAt(p, actArg(args, 1), "cannot use starred expression here"), true
	case "InvalidGroup1":
		return actRaiseSyntaxErrorAt(p, actArg(args, 1), "cannot use double starred expression here"), true

	case "InvalidImport0":
		return actRaiseSyntaxErrorStartingFrom(p, actArg(args, 0), "Did you mean to use 'from ... import ...' instead?"), true
	case "InvalidImport1":
		return actRaiseSyntaxErrorStartingFrom(p, actArg(args, 1), "Expected one or more names after 'import'"), true

	case "InvalidDottedAsName0":
		a := actArg(args, 2)
		return actRaiseSyntaxErrorAt(p, a, "cannot use "+actGetExprName(a)+" as import target"), true
	case "InvalidImportFromAsName0":
		a := actArg(args, 2)
		return actRaiseSyntaxErrorAt(p, a, "cannot use "+actGetExprName(a)+" as import target"), true
	case "InvalidImportFrom0":
		return actRaiseSyntaxErrorAt(p, actArg(args, 3), "use 'lazy from ... ' instead of 'from ... lazy import'"), true

	case "InvalidImportFromTargets0":
		return actRaiseSyntaxError(p, "trailing comma not allowed without surrounding parentheses"), true
	case "InvalidImportFromTargets1":
		return actRaiseSyntaxErrorStartingFrom(p, actArg(args, 0), "Expected one or more names after 'import'"), true

	case "InvalidWithStmt0":
		return actRaiseSyntaxErrorAt(p, actArg(args, 3), "the last 'with' item has a trailing comma"), true
	case "InvalidWithStmt1":
		return actRaiseSyntaxError(p, "expected ':'"), true
	case "InvalidWithStmt2":
		return actRaiseSyntaxError(p, "expected ':'"), true
	case "InvalidWithStmtIndent0":
		return actRaiseIndentationError(p, "expected an indented block after 'with' statement on line "+
			actIntString(actToken(args, 1).Line)), true
	case "InvalidWithStmtIndent1":
		return actRaiseIndentationError(p, "expected an indented block after 'with' statement on line "+
			actIntString(actToken(args, 1).Line)), true

	case "InvalidTryStmt0":
		return actRaiseIndentationError(p, "expected an indented block after 'try' statement on line "+
			actIntString(actToken(args, 0).Line)), true
	case "InvalidTryStmt1":
		return actRaiseSyntaxError(p, "expected 'except' or 'finally' block"), true
	case "InvalidTryStmt2":
		return actRaiseSyntaxErrorRange(p, actArg(args, 4), actArg(args, 5),
			"cannot have both 'except' and 'except*' on the same 'try'"), true
	case "InvalidTryStmt3":
		return actRaiseSyntaxErrorAt(p, actArg(args, 4), "cannot have both 'except' and 'except*' on the same 'try'"), true

	case "InvalidExceptStmt0":
		return actRaiseSyntaxErrorStartingFrom(p, actArg(args, 1),
			"multiple exception types must be parenthesized when using 'as'"), true
	case "InvalidExceptStmt1":
		return actRaiseSyntaxError(p, "expected ':'"), true
	case "InvalidExceptStmt2":
		return actRaiseSyntaxError(p, "expected ':'"), true
	case "InvalidExceptStmt3":
		a := actArg(args, 3)
		return actRaiseSyntaxErrorAt(p, a, "cannot use except statement with "+actGetExprName(a)), true

	case "InvalidExceptStarStmt0":
		return actRaiseSyntaxErrorStartingFrom(p, actArg(args, 2),
			"multiple exception types must be parenthesized when using 'as'"), true
	case "InvalidExceptStarStmt1":
		return actRaiseSyntaxError(p, "expected ':'"), true
	case "InvalidExceptStarStmt2":
		return actRaiseSyntaxError(p, "expected one or more exception types"), true
	case "InvalidExceptStarStmt3":
		a := actArg(args, 4)
		return actRaiseSyntaxErrorAt(p, a, "cannot use except* statement with "+actGetExprName(a)), true

	case "InvalidFinallyStmt0":
		return actRaiseIndentationError(p, "expected an indented block after 'finally' statement on line "+
			actIntString(actToken(args, 0).Line)), true
	case "InvalidExceptStmtIndent0":
		return actRaiseIndentationError(p, "expected an indented block after 'except' statement on line "+
			actIntString(actToken(args, 0).Line)), true
	case "InvalidExceptStmtIndent1":
		return actRaiseIndentationError(p, "expected an indented block after 'except' statement on line "+
			actIntString(actToken(args, 0).Line)), true
	case "InvalidExceptStarStmtIndent0":
		return actRaiseIndentationError(p, "expected an indented block after 'except*' statement on line "+
			actIntString(actToken(args, 0).Line)), true

	case "InvalidMatchStmt0":
		return actRaiseSyntaxError(p, "expected ':'"), true
	case "InvalidMatchStmt1":
		return actRaiseIndentationError(p, "expected an indented block after 'match' statement on line "+
			actIntString(actToken(args, 0).Line)), true
	case "InvalidMatchStmt2":
		return actRaiseSyntaxErrorRange(p, actArg(args, 0), actArg(args, 3), "case statement must be inside match statement"), true

	case "InvalidCaseBlock0":
		return actRaiseSyntaxError(p, "expected ':'"), true
	case "InvalidCaseBlock1":
		return actRaiseIndentationError(p, "expected an indented block after 'case' statement on line "+
			actIntString(actToken(args, 0).Line)), true

	case "InvalidAsPattern0":
		return actRaiseSyntaxErrorAt(p, actArg(args, 2), "cannot use '_' as a target"), true
	case "InvalidAsPattern1":
		a := actArg(args, 2)
		return actRaiseSyntaxErrorAt(p, a, "cannot use "+actGetExprName(a)+" as pattern target"), true
	case "InvalidClassPattern0":
		a := actArg(args, 2)
		return actRaiseSyntaxErrorRange(p, actFirstItem(a), actLastItem(a), "positional patterns follow keyword patterns"), true
	case "InvalidMappingPattern0":
		return actRaiseSyntaxErrorAt(p, actArg(args, 2),
			"double star pattern must be the last (right-most) subpattern in the mapping pattern"), true

	case "InvalidIfStmt0":
		return actRaiseSyntaxError(p, "expected ':'"), true
	case "InvalidIfStmt1":
		return actRaiseIndentationError(p, "expected an indented block after 'if' statement on line "+
			actIntString(actToken(args, 0).Line)), true
	case "InvalidElifStmt0":
		return actRaiseSyntaxError(p, "expected ':'"), true
	case "InvalidElifStmt1":
		return actRaiseIndentationError(p, "expected an indented block after 'elif' statement on line "+
			actIntString(actToken(args, 0).Line)), true
	case "InvalidElseStmt0":
		return actRaiseIndentationError(p, "expected an indented block after 'else' statement on line "+
			actIntString(actToken(args, 0).Line)), true
	case "InvalidElseStmt1":
		return actRaiseSyntaxError(p, "'elif' block follows an 'else' block"), true

	case "InvalidWhileStmt0":
		return actRaiseSyntaxError(p, "expected ':'"), true
	case "InvalidWhileStmt1":
		return actRaiseIndentationError(p, "expected an indented block after 'while' statement on line "+
			actIntString(actToken(args, 0).Line)), true
	case "InvalidForStmt0":
		return actRaiseSyntaxError(p, "expected ':'"), true
	case "InvalidForStmt1":
		return actRaiseIndentationError(p, "expected an indented block after 'for' statement on line "+
			actIntString(actToken(args, 1).Line)), true

	case "InvalidDefRaw0":
		return actRaiseIndentationError(p, "expected an indented block after function definition on line "+
			actIntString(actToken(args, 1).Line)), true
	case "InvalidClassDefRaw0":
		return actRaiseSyntaxError(p, "expected ':'"), true
	case "InvalidClassDefRaw1":
		return actRaiseIndentationError(p, "expected an indented block after class definition on line "+
			actIntString(actToken(args, 0).Line)), true

	case "InvalidDoubleStarredKvpairs2":
		return actRaiseSyntaxErrorAt(p, actArg(args, 1), "expression expected after dictionary key and ':'"), true
	case "InvalidKvpairUnpacking0":
		return actRaiseSyntaxErrorRange(p, actArg(args, 0), actArg(args, 1),
			"invalid double starred expression. Did you forget to wrap the conditional expression in parentheses?"), true
	case "InvalidKvpairUnpacking1":
		return actRaiseSyntaxErrorRange(p, actArg(args, 0), actArg(args, 1), "cannot use a starred expression in a dictionary key"), true
	case "InvalidKvpairUnpacking2":
		return actRaiseSyntaxErrorRange(p, actArg(args, 0), actArg(args, 1), "cannot use dict unpacking in a dictionary key"), true
	case "InvalidKvpairUnpacking3":
		return actRaiseSyntaxErrorRange(p, actArg(args, 2), actArg(args, 3), "cannot use a starred expression in a dictionary value"), true
	case "InvalidKvpairUnpacking4":
		return actRaiseSyntaxErrorRange(p, actArg(args, 2), actArg(args, 3), "cannot use dict unpacking in a dictionary value"), true
	case "InvalidKvpair0":
		return actRaiseKvpairNoColon(p, actArg(args, 0)), true
	case "InvalidKvpair1":
		return actRaiseSyntaxErrorStartingFrom(p, actArg(args, 2), "cannot use a starred expression in a dictionary value"), true
	case "InvalidKvpair2":
		return actRaiseSyntaxErrorStartingFrom(p, actArg(args, 2), "cannot use dict unpacking in a dictionary value"), true
	case "InvalidKvpair3":
		return actRaiseSyntaxErrorAt(p, actArg(args, 1), "expression expected after dictionary key and ':'"), true

	case "InvalidStarredExpressionUnpacking0":
		return actRaiseSyntaxErrorRange(p, actArg(args, 0), actArg(args, 1),
			"invalid starred expression. Did you forget to wrap the conditional expression in parentheses?"), true
	case "InvalidStarredExpressionUnpacking1":
		return actRaiseSyntaxErrorRange(p, actArg(args, 0), actArg(args, 3), "cannot assign to iterable argument unpacking"), true
	case "InvalidStarredExpressionUnpackingSequence0":
		return actRaiseSyntaxErrorAt(p, actArg(args, 0), "cannot use dict unpacking here"), true
	case "InvalidStarredExpression0":
		return actRaiseSyntaxError(p, "Invalid star expression"), true

	case "InvalidFstringReplacementField0":
		return actRaiseSyntaxErrorAt(p, actArg(args, 1), "f-string: valid expression required before '='"), true
	case "InvalidFstringReplacementField1":
		return actRaiseSyntaxErrorAt(p, actArg(args, 1), "f-string: valid expression required before '!'"), true
	case "InvalidFstringReplacementField2":
		return actRaiseSyntaxErrorAt(p, actArg(args, 1), "f-string: valid expression required before ':'"), true
	case "InvalidFstringReplacementField3":
		return actRaiseSyntaxErrorAt(p, actArg(args, 1), "f-string: valid expression required before '}'"), true
	case "InvalidFstringReplacementField4":
		return actRaiseSyntaxErrorNext(p, "f-string: expecting a valid expression after '{'"), true
	case "InvalidFstringReplacementField5":
		return actRaiseSyntaxErrorNext(p, "f-string: expecting '=', or '!', or ':', or '}'"), true
	case "InvalidFstringReplacementField6":
		return actRaiseSyntaxErrorNext(p, "f-string: expecting '!', or ':', or '}'"), true
	case "InvalidFstringReplacementField8":
		return actRaiseSyntaxErrorNext(p, "f-string: expecting ':' or '}'"), true
	case "InvalidFstringReplacementField9":
		return actRaiseSyntaxErrorNext(p, "f-string: expecting '}', or format specs"), true
	case "InvalidFstringReplacementField10":
		return actRaiseSyntaxErrorNext(p, "f-string: expecting '}'"), true
	case "InvalidFstringConversionCharacter0":
		return actRaiseSyntaxErrorNext(p, "f-string: missing conversion character"), true
	case "InvalidFstringConversionCharacter1":
		return actRaiseSyntaxErrorNext(p, "f-string: invalid conversion character"), true

	case "InvalidTstringReplacementField0":
		return actRaiseSyntaxErrorAt(p, actArg(args, 1), "t-string: valid expression required before '='"), true
	case "InvalidTstringReplacementField1":
		return actRaiseSyntaxErrorAt(p, actArg(args, 1), "t-string: valid expression required before '!'"), true
	case "InvalidTstringReplacementField2":
		return actRaiseSyntaxErrorAt(p, actArg(args, 1), "t-string: valid expression required before ':'"), true
	case "InvalidTstringReplacementField3":
		return actRaiseSyntaxErrorAt(p, actArg(args, 1), "t-string: valid expression required before '}'"), true
	case "InvalidTstringReplacementField4":
		return actRaiseSyntaxErrorNext(p, "t-string: expecting a valid expression after '{'"), true
	case "InvalidTstringReplacementField5":
		return actRaiseSyntaxErrorNext(p, "t-string: expecting '=', or '!', or ':', or '}'"), true
	case "InvalidTstringReplacementField6":
		return actRaiseSyntaxErrorNext(p, "t-string: expecting '!', or ':', or '}'"), true
	case "InvalidTstringReplacementField8":
		return actRaiseSyntaxErrorNext(p, "t-string: expecting ':' or '}'"), true
	case "InvalidTstringReplacementField9":
		return actRaiseSyntaxErrorNext(p, "t-string: expecting '}', or format specs"), true
	case "InvalidTstringReplacementField10":
		return actRaiseSyntaxErrorNext(p, "t-string: expecting '}'"), true
	case "InvalidTstringConversionCharacter0":
		return actRaiseSyntaxErrorNext(p, "t-string: missing conversion character"), true
	case "InvalidTstringConversionCharacter1":
		return actRaiseSyntaxErrorNext(p, "t-string: invalid conversion character"), true

	case "InvalidStringTstringConcat0":
		return actRaiseSyntaxErrorRange(p, actLastItem(actArg(args, 0)), actArg(args, 1),
			"cannot mix t-string literals with string or bytes literals"), true
	case "InvalidStringTstringConcat1":
		return actRaiseSyntaxErrorRange(p, actLastItem(actArg(args, 0)), actArg(args, 1),
			"cannot mix t-string literals with string or bytes literals"), true

	case "InvalidArithmetic0":
		return actRaiseSyntaxErrorRange(p, actArg(args, 2), actArg(args, 3), "'not' after an operator must be parenthesized"), true
	case "InvalidFactor0":
		return actRaiseSyntaxErrorRange(p, actArg(args, 1), actArg(args, 2), "'not' after an operator must be parenthesized"), true

	case "InvalidTypeParams0":
		return actRaiseSyntaxErrorStartingFrom(p, actArg(args, 1), "Type parameter list cannot be empty"), true

	case "InvalidNoteq0":
		if !actTokensAdjacent(p, actArg(args, 0), actArg(args, 1)) {
			return nil, true
		}
		return actRaiseSyntaxErrorRange(p, actArg(args, 0), actArg(args, 1),
			"invalid syntax.  Maybe you meant '!=' instead of '<>'?"), true
	}
	return nil, false
}

// actLastCompItem returns the last if condition or iterable of the last
// comprehension in a comprehensions binding.
func actLastCompItem(v any) any {
	comps := actComprehensionItems(v)
	if len(comps) == 0 {
		return nil
	}
	return actLastComprehensionItem(comps[len(comps)-1])
}

// actNameText returns the identifier text of a NAME token or ast.Name.
func actNameText(v any) string {
	switch x := v.(type) {
	case pegenrt.Token:
		return x.Text
	case *ast.Name:
		if x != nil {
			return string(x.Id)
		}
	}
	return ""
}
