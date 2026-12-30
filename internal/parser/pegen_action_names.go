// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file holds the action entry points the Go backend emits for the
// alternatives of Grammar/python.gram whose action is not a plain
// pass-through.  Each entry point forwards its bindings, in grammar order,
// to runPegenAction under the action key <Rule><AltIndex>; the ported C
// action bodies live in pegen_actions*.go.  The signatures are variadic
// because every python.gram rule type maps to Go's any in this package;
// the actions read their bindings with the helpers in
// pegen_actions_helpers.go.

import "github.com/go-python/gpython/internal/pegenrt"

// actionArgs0 runs the Args0 action.
func actionArgs0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Args0", p, args)
}

// actionArgs1 runs the Args1 action.
func actionArgs1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Args1", p, args)
}

// actionAsPattern0 runs the AsPattern0 action.
func actionAsPattern0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("AsPattern0", p, args)
}

// actionAssertStmt1 runs the AssertStmt1 action.
func actionAssertStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("AssertStmt1", p, args)
}

// actionAssignment0 runs the Assignment0 action.
func actionAssignment0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Assignment0", p, args)
}

// actionAssignment1 runs the Assignment1 action.
func actionAssignment1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Assignment1", p, args)
}

// actionAssignment2 runs the Assignment2 action.
func actionAssignment2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Assignment2", p, args)
}

// actionAssignment3 runs the Assignment3 action.
func actionAssignment3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Assignment3", p, args)
}

// actionAssignmentExpression0 runs the AssignmentExpression0 action.
func actionAssignmentExpression0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("AssignmentExpression0", p, args)
}

// actionAtom1 runs the Atom1 action.
func actionAtom1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Atom1", p, args)
}

// actionAtom2 runs the Atom2 action.
func actionAtom2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Atom2", p, args)
}

// actionAtom3 runs the Atom3 action.
func actionAtom3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Atom3", p, args)
}

// actionAtom9 runs the Atom9 action.
func actionAtom9(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Atom9", p, args)
}

// actionAttr0 runs the Attr0 action.
func actionAttr0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Attr0", p, args)
}

// actionAugassign0 runs the Augassign0 action.
func actionAugassign0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Augassign0", p, args)
}

// actionAugassign1 runs the Augassign1 action.
func actionAugassign1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Augassign1", p, args)
}

// actionAugassign10 runs the Augassign10 action.
func actionAugassign10(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Augassign10", p, args)
}

// actionAugassign11 runs the Augassign11 action.
func actionAugassign11(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Augassign11", p, args)
}

// actionAugassign12 runs the Augassign12 action.
func actionAugassign12(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Augassign12", p, args)
}

// actionAugassign2 runs the Augassign2 action.
func actionAugassign2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Augassign2", p, args)
}

// actionAugassign3 runs the Augassign3 action.
func actionAugassign3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Augassign3", p, args)
}

// actionAugassign4 runs the Augassign4 action.
func actionAugassign4(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Augassign4", p, args)
}

// actionAugassign5 runs the Augassign5 action.
func actionAugassign5(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Augassign5", p, args)
}

// actionAugassign6 runs the Augassign6 action.
func actionAugassign6(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Augassign6", p, args)
}

// actionAugassign7 runs the Augassign7 action.
func actionAugassign7(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Augassign7", p, args)
}

// actionAugassign8 runs the Augassign8 action.
func actionAugassign8(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Augassign8", p, args)
}

// actionAugassign9 runs the Augassign9 action.
func actionAugassign9(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Augassign9", p, args)
}

// actionAwaitPrimary0 runs the AwaitPrimary0 action.
func actionAwaitPrimary0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("AwaitPrimary0", p, args)
}

// actionBitwiseAnd0 runs the BitwiseAnd0 action.
func actionBitwiseAnd0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("BitwiseAnd0", p, args)
}

// actionBitwiseOr0 runs the BitwiseOr0 action.
func actionBitwiseOr0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("BitwiseOr0", p, args)
}

// actionBitwiseXor0 runs the BitwiseXor0 action.
func actionBitwiseXor0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("BitwiseXor0", p, args)
}

// actionBreakStmt0 runs the BreakStmt0 action.
func actionBreakStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("BreakStmt0", p, args)
}

// actionCapturePattern0 runs the CapturePattern0 action.
func actionCapturePattern0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("CapturePattern0", p, args)
}

// actionCaseBlock1 runs the CaseBlock1 action.
func actionCaseBlock1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("CaseBlock1", p, args)
}

// actionClassDef0 runs the ClassDef0 action.
func actionClassDef0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ClassDef0", p, args)
}

// actionClassDefRaw1 runs the ClassDefRaw1 action.
func actionClassDefRaw1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ClassDefRaw1", p, args)
}

// actionClassPattern0 runs the ClassPattern0 action.
func actionClassPattern0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ClassPattern0", p, args)
}

// actionClassPattern1 runs the ClassPattern1 action.
func actionClassPattern1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ClassPattern1", p, args)
}

// actionClassPattern2 runs the ClassPattern2 action.
func actionClassPattern2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ClassPattern2", p, args)
}

// actionClassPattern3 runs the ClassPattern3 action.
func actionClassPattern3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ClassPattern3", p, args)
}

// actionComparison0 runs the Comparison0 action.
func actionComparison0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Comparison0", p, args)
}

// actionComplexNumber0 runs the ComplexNumber0 action.
func actionComplexNumber0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ComplexNumber0", p, args)
}

// actionComplexNumber1 runs the ComplexNumber1 action.
func actionComplexNumber1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ComplexNumber1", p, args)
}

// actionConjunction0 runs the Conjunction0 action.
func actionConjunction0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Conjunction0", p, args)
}

// actionContinueStmt0 runs the ContinueStmt0 action.
func actionContinueStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ContinueStmt0", p, args)
}

// actionDelStmt0 runs the DelStmt0 action.
func actionDelStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("DelStmt0", p, args)
}

// actionDelTAtom0 runs the DelTAtom0 action.
func actionDelTAtom0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("DelTAtom0", p, args)
}

// actionDelTAtom1 runs the DelTAtom1 action.
func actionDelTAtom1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("DelTAtom1", p, args)
}

// actionDelTAtom2 runs the DelTAtom2 action.
func actionDelTAtom2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("DelTAtom2", p, args)
}

// actionDelTAtom3 runs the DelTAtom3 action.
func actionDelTAtom3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("DelTAtom3", p, args)
}

// actionDelTarget0 runs the DelTarget0 action.
func actionDelTarget0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("DelTarget0", p, args)
}

// actionDelTarget1 runs the DelTarget1 action.
func actionDelTarget1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("DelTarget1", p, args)
}

// actionDict0 runs the Dict0 action.
func actionDict0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Dict0", p, args)
}

// actionDictcomp0 runs the Dictcomp0 action.
func actionDictcomp0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Dictcomp0", p, args)
}

// actionDictcomp1 runs the Dictcomp1 action.
func actionDictcomp1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Dictcomp1", p, args)
}

// actionDisjunction0 runs the Disjunction0 action.
func actionDisjunction0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Disjunction0", p, args)
}

// actionDottedAsName1 runs the DottedAsName1 action.
func actionDottedAsName1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("DottedAsName1", p, args)
}

// actionDottedName0 runs the DottedName0 action.
func actionDottedName0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("DottedName0", p, args)
}

// actionDoubleStarredKvpair0 runs the DoubleStarredKvpair0 action.
func actionDoubleStarredKvpair0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("DoubleStarredKvpair0", p, args)
}

// actionElifStmt1 runs the ElifStmt1 action.
func actionElifStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ElifStmt1", p, args)
}

// actionElifStmt2 runs the ElifStmt2 action.
func actionElifStmt2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ElifStmt2", p, args)
}

// actionEqBitwiseOr0 runs the EqBitwiseOr0 action.
func actionEqBitwiseOr0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("EqBitwiseOr0", p, args)
}

// actionEval0 runs the Eval0 action.
func actionEval0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Eval0", p, args)
}

// actionExceptBlock1 runs the ExceptBlock1 action.
func actionExceptBlock1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ExceptBlock1", p, args)
}

// actionExceptBlock2 runs the ExceptBlock2 action.
func actionExceptBlock2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ExceptBlock2", p, args)
}

// actionExceptBlock3 runs the ExceptBlock3 action.
func actionExceptBlock3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ExceptBlock3", p, args)
}

// actionExceptBlock4 runs the ExceptBlock4 action.
func actionExceptBlock4(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ExceptBlock4", p, args)
}

// actionExceptStarBlock1 runs the ExceptStarBlock1 action.
func actionExceptStarBlock1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ExceptStarBlock1", p, args)
}

// actionExceptStarBlock2 runs the ExceptStarBlock2 action.
func actionExceptStarBlock2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ExceptStarBlock2", p, args)
}

// actionExceptStarBlock3 runs the ExceptStarBlock3 action.
func actionExceptStarBlock3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ExceptStarBlock3", p, args)
}

// actionExpressionWithoutInvalid0 runs the ExpressionWithoutInvalid0 action.
func actionExpressionWithoutInvalid0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ExpressionWithoutInvalid0", p, args)
}

// actionExpressions0 runs the Expressions0 action.
func actionExpressions0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Expressions0", p, args)
}

// actionExpressions1 runs the Expressions1 action.
func actionExpressions1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Expressions1", p, args)
}

// actionFactor0 runs the Factor0 action.
func actionFactor0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Factor0", p, args)
}

// actionFactor1 runs the Factor1 action.
func actionFactor1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Factor1", p, args)
}

// actionFactor2 runs the Factor2 action.
func actionFactor2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Factor2", p, args)
}

// actionFile0 runs the File0 action.
func actionFile0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("File0", p, args)
}

// actionForIfClause0 runs the ForIfClause0 action.
func actionForIfClause0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ForIfClause0", p, args)
}

// actionForIfClause1 runs the ForIfClause1 action.
func actionForIfClause1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ForIfClause1", p, args)
}

// actionForStmt1 runs the ForStmt1 action.
func actionForStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ForStmt1", p, args)
}

// actionForStmt2 runs the ForStmt2 action.
func actionForStmt2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ForStmt2", p, args)
}

// actionFstring0 runs the Fstring0 action.
func actionFstring0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Fstring0", p, args)
}

// actionFstringConversion0 runs the FstringConversion0 action.
func actionFstringConversion0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("FstringConversion0", p, args)
}

// actionFstringFormatSpec0 runs the FstringFormatSpec0 action.
func actionFstringFormatSpec0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("FstringFormatSpec0", p, args)
}

// actionFstringFullFormatSpec0 runs the FstringFullFormatSpec0 action.
func actionFstringFullFormatSpec0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("FstringFullFormatSpec0", p, args)
}

// actionFstringMiddle1 runs the FstringMiddle1 action.
func actionFstringMiddle1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("FstringMiddle1", p, args)
}

// actionFstringReplacementField0 runs the FstringReplacementField0 action.
func actionFstringReplacementField0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("FstringReplacementField0", p, args)
}

// actionFuncType0 runs the FuncType0 action.
func actionFuncType0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("FuncType0", p, args)
}

// actionFunctionDef0 runs the FunctionDef0 action.
func actionFunctionDef0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("FunctionDef0", p, args)
}

// actionFunctionDefRaw1 runs the FunctionDefRaw1 action.
func actionFunctionDefRaw1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("FunctionDefRaw1", p, args)
}

// actionFunctionDefRaw2 runs the FunctionDefRaw2 action.
func actionFunctionDefRaw2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("FunctionDefRaw2", p, args)
}

// actionGenexp0 runs the Genexp0 action.
func actionGenexp0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Genexp0", p, args)
}

// actionGlobalStmt0 runs the GlobalStmt0 action.
func actionGlobalStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("GlobalStmt0", p, args)
}

// actionGtBitwiseOr0 runs the GtBitwiseOr0 action.
func actionGtBitwiseOr0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("GtBitwiseOr0", p, args)
}

// actionGteBitwiseOr0 runs the GteBitwiseOr0 action.
func actionGteBitwiseOr0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("GteBitwiseOr0", p, args)
}

// actionIfExpression0 runs the IfExpression0 action.
func actionIfExpression0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("IfExpression0", p, args)
}

// actionIfStmt1 runs the IfStmt1 action.
func actionIfStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("IfStmt1", p, args)
}

// actionIfStmt2 runs the IfStmt2 action.
func actionIfStmt2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("IfStmt2", p, args)
}

// actionImaginaryNumber0 runs the ImaginaryNumber0 action.
func actionImaginaryNumber0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ImaginaryNumber0", p, args)
}

// actionImportFrom1 runs the ImportFrom1 action.
func actionImportFrom1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ImportFrom1", p, args)
}

// actionImportFrom2 runs the ImportFrom2 action.
func actionImportFrom2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ImportFrom2", p, args)
}

// actionImportFromAsName1 runs the ImportFromAsName1 action.
func actionImportFromAsName1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ImportFromAsName1", p, args)
}

// actionImportFromTargets2 runs the ImportFromTargets2 action.
func actionImportFromTargets2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ImportFromTargets2", p, args)
}

// actionImportName0 runs the ImportName0 action.
func actionImportName0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ImportName0", p, args)
}

// actionInBitwiseOr0 runs the InBitwiseOr0 action.
func actionInBitwiseOr0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InBitwiseOr0", p, args)
}

// actionInteractive0 runs the Interactive0 action.
func actionInteractive0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Interactive0", p, args)
}

// actionInvalidArguments0 runs the InvalidArguments0 action.
func actionInvalidArguments0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidArguments0", p, args)
}

// actionInvalidArguments1 runs the InvalidArguments1 action.
func actionInvalidArguments1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidArguments1", p, args)
}

// actionInvalidArguments2 runs the InvalidArguments2 action.
func actionInvalidArguments2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidArguments2", p, args)
}

// actionInvalidArguments3 runs the InvalidArguments3 action.
func actionInvalidArguments3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidArguments3", p, args)
}

// actionInvalidArguments4 runs the InvalidArguments4 action.
func actionInvalidArguments4(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidArguments4", p, args)
}

// actionInvalidArguments5 runs the InvalidArguments5 action.
func actionInvalidArguments5(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidArguments5", p, args)
}

// actionInvalidArguments6 runs the InvalidArguments6 action.
func actionInvalidArguments6(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidArguments6", p, args)
}

// actionInvalidArithmetic0 runs the InvalidArithmetic0 action.
func actionInvalidArithmetic0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidArithmetic0", p, args)
}

// actionInvalidAsPattern0 runs the InvalidAsPattern0 action.
func actionInvalidAsPattern0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidAsPattern0", p, args)
}

// actionInvalidAsPattern1 runs the InvalidAsPattern1 action.
func actionInvalidAsPattern1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidAsPattern1", p, args)
}

// actionInvalidAssertStmt0 runs the InvalidAssertStmt0 action.
func actionInvalidAssertStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidAssertStmt0", p, args)
}

// actionInvalidAssertStmt1 runs the InvalidAssertStmt1 action.
func actionInvalidAssertStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidAssertStmt1", p, args)
}

// actionInvalidAssertStmt2 runs the InvalidAssertStmt2 action.
func actionInvalidAssertStmt2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidAssertStmt2", p, args)
}

// actionInvalidAssertStmt3 runs the InvalidAssertStmt3 action.
func actionInvalidAssertStmt3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidAssertStmt3", p, args)
}

// actionInvalidAssignment0 runs the InvalidAssignment0 action.
func actionInvalidAssignment0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidAssignment0", p, args)
}

// actionInvalidAssignment1 runs the InvalidAssignment1 action.
func actionInvalidAssignment1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidAssignment1", p, args)
}

// actionInvalidAssignment2 runs the InvalidAssignment2 action.
func actionInvalidAssignment2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidAssignment2", p, args)
}

// actionInvalidAssignment3 runs the InvalidAssignment3 action.
func actionInvalidAssignment3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidAssignment3", p, args)
}

// actionInvalidAssignment4 runs the InvalidAssignment4 action.
func actionInvalidAssignment4(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidAssignment4", p, args)
}

// actionInvalidAssignment5 runs the InvalidAssignment5 action.
func actionInvalidAssignment5(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidAssignment5", p, args)
}

// actionInvalidBlock0 runs the InvalidBlock0 action.
func actionInvalidBlock0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidBlock0", p, args)
}

// actionInvalidCaseBlock0 runs the InvalidCaseBlock0 action.
func actionInvalidCaseBlock0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidCaseBlock0", p, args)
}

// actionInvalidCaseBlock1 runs the InvalidCaseBlock1 action.
func actionInvalidCaseBlock1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidCaseBlock1", p, args)
}

// actionInvalidClassDefRaw0 runs the InvalidClassDefRaw0 action.
func actionInvalidClassDefRaw0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidClassDefRaw0", p, args)
}

// actionInvalidClassDefRaw1 runs the InvalidClassDefRaw1 action.
func actionInvalidClassDefRaw1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidClassDefRaw1", p, args)
}

// actionInvalidClassPattern0 runs the InvalidClassPattern0 action.
func actionInvalidClassPattern0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidClassPattern0", p, args)
}

// actionInvalidComprehension0 runs the InvalidComprehension0 action.
func actionInvalidComprehension0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidComprehension0", p, args)
}

// actionInvalidComprehension1 runs the InvalidComprehension1 action.
func actionInvalidComprehension1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidComprehension1", p, args)
}

// actionInvalidComprehension2 runs the InvalidComprehension2 action.
func actionInvalidComprehension2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidComprehension2", p, args)
}

// actionInvalidComprehension3 runs the InvalidComprehension3 action.
func actionInvalidComprehension3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidComprehension3", p, args)
}

// actionInvalidDefRaw0 runs the InvalidDefRaw0 action.
func actionInvalidDefRaw0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidDefRaw0", p, args)
}

// actionInvalidDefault0 runs the InvalidDefault0 action.
func actionInvalidDefault0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidDefault0", p, args)
}

// actionInvalidDelStmt0 runs the InvalidDelStmt0 action.
func actionInvalidDelStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidDelStmt0", p, args)
}

// actionInvalidDottedAsName0 runs the InvalidDottedAsName0 action.
func actionInvalidDottedAsName0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidDottedAsName0", p, args)
}

// actionInvalidDoubleStarredKvpairs2 runs the InvalidDoubleStarredKvpairs2 action.
func actionInvalidDoubleStarredKvpairs2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidDoubleStarredKvpairs2", p, args)
}

// actionInvalidDoubleTypeComments0 runs the InvalidDoubleTypeComments0 action.
func actionInvalidDoubleTypeComments0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidDoubleTypeComments0", p, args)
}

// actionInvalidElifStmt0 runs the InvalidElifStmt0 action.
func actionInvalidElifStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidElifStmt0", p, args)
}

// actionInvalidElifStmt1 runs the InvalidElifStmt1 action.
func actionInvalidElifStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidElifStmt1", p, args)
}

// actionInvalidElseStmt0 runs the InvalidElseStmt0 action.
func actionInvalidElseStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidElseStmt0", p, args)
}

// actionInvalidElseStmt1 runs the InvalidElseStmt1 action.
func actionInvalidElseStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidElseStmt1", p, args)
}

// actionInvalidExceptStarStmt0 runs the InvalidExceptStarStmt0 action.
func actionInvalidExceptStarStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidExceptStarStmt0", p, args)
}

// actionInvalidExceptStarStmt1 runs the InvalidExceptStarStmt1 action.
func actionInvalidExceptStarStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidExceptStarStmt1", p, args)
}

// actionInvalidExceptStarStmt2 runs the InvalidExceptStarStmt2 action.
func actionInvalidExceptStarStmt2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidExceptStarStmt2", p, args)
}

// actionInvalidExceptStarStmt3 runs the InvalidExceptStarStmt3 action.
func actionInvalidExceptStarStmt3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidExceptStarStmt3", p, args)
}

// actionInvalidExceptStarStmtIndent0 runs the InvalidExceptStarStmtIndent0 action.
func actionInvalidExceptStarStmtIndent0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidExceptStarStmtIndent0", p, args)
}

// actionInvalidExceptStmt0 runs the InvalidExceptStmt0 action.
func actionInvalidExceptStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidExceptStmt0", p, args)
}

// actionInvalidExceptStmt1 runs the InvalidExceptStmt1 action.
func actionInvalidExceptStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidExceptStmt1", p, args)
}

// actionInvalidExceptStmt2 runs the InvalidExceptStmt2 action.
func actionInvalidExceptStmt2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidExceptStmt2", p, args)
}

// actionInvalidExceptStmt3 runs the InvalidExceptStmt3 action.
func actionInvalidExceptStmt3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidExceptStmt3", p, args)
}

// actionInvalidExceptStmtIndent0 runs the InvalidExceptStmtIndent0 action.
func actionInvalidExceptStmtIndent0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidExceptStmtIndent0", p, args)
}

// actionInvalidExceptStmtIndent1 runs the InvalidExceptStmtIndent1 action.
func actionInvalidExceptStmtIndent1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidExceptStmtIndent1", p, args)
}

// actionInvalidExpression0 runs the InvalidExpression0 action.
func actionInvalidExpression0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidExpression0", p, args)
}

// actionInvalidExpression1 runs the InvalidExpression1 action.
func actionInvalidExpression1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidExpression1", p, args)
}

// actionInvalidExpression2 runs the InvalidExpression2 action.
func actionInvalidExpression2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidExpression2", p, args)
}

// actionInvalidExpression3 runs the InvalidExpression3 action.
func actionInvalidExpression3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidExpression3", p, args)
}

// actionInvalidExpression4 runs the InvalidExpression4 action.
func actionInvalidExpression4(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidExpression4", p, args)
}

// actionInvalidExpression5 runs the InvalidExpression5 action.
func actionInvalidExpression5(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidExpression5", p, args)
}

// actionInvalidExpression6 runs the InvalidExpression6 action.
func actionInvalidExpression6(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidExpression6", p, args)
}

// actionInvalidFactor0 runs the InvalidFactor0 action.
func actionInvalidFactor0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidFactor0", p, args)
}

// actionInvalidFinallyStmt0 runs the InvalidFinallyStmt0 action.
func actionInvalidFinallyStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidFinallyStmt0", p, args)
}

// actionInvalidForIfClause0 runs the InvalidForIfClause0 action.
func actionInvalidForIfClause0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidForIfClause0", p, args)
}

// actionInvalidForStmt0 runs the InvalidForStmt0 action.
func actionInvalidForStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidForStmt0", p, args)
}

// actionInvalidForStmt1 runs the InvalidForStmt1 action.
func actionInvalidForStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidForStmt1", p, args)
}

// actionInvalidForTarget0 runs the InvalidForTarget0 action.
func actionInvalidForTarget0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidForTarget0", p, args)
}

// actionInvalidFstringConversionCharacter0 runs the InvalidFstringConversionCharacter0 action.
func actionInvalidFstringConversionCharacter0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidFstringConversionCharacter0", p, args)
}

// actionInvalidFstringConversionCharacter1 runs the InvalidFstringConversionCharacter1 action.
func actionInvalidFstringConversionCharacter1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidFstringConversionCharacter1", p, args)
}

// actionInvalidFstringReplacementField0 runs the InvalidFstringReplacementField0 action.
func actionInvalidFstringReplacementField0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidFstringReplacementField0", p, args)
}

// actionInvalidFstringReplacementField1 runs the InvalidFstringReplacementField1 action.
func actionInvalidFstringReplacementField1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidFstringReplacementField1", p, args)
}

// actionInvalidFstringReplacementField10 runs the InvalidFstringReplacementField10 action.
func actionInvalidFstringReplacementField10(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidFstringReplacementField10", p, args)
}

// actionInvalidFstringReplacementField2 runs the InvalidFstringReplacementField2 action.
func actionInvalidFstringReplacementField2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidFstringReplacementField2", p, args)
}

// actionInvalidFstringReplacementField3 runs the InvalidFstringReplacementField3 action.
func actionInvalidFstringReplacementField3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidFstringReplacementField3", p, args)
}

// actionInvalidFstringReplacementField4 runs the InvalidFstringReplacementField4 action.
func actionInvalidFstringReplacementField4(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidFstringReplacementField4", p, args)
}

// actionInvalidFstringReplacementField5 runs the InvalidFstringReplacementField5 action.
func actionInvalidFstringReplacementField5(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidFstringReplacementField5", p, args)
}

// actionInvalidFstringReplacementField6 runs the InvalidFstringReplacementField6 action.
func actionInvalidFstringReplacementField6(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidFstringReplacementField6", p, args)
}

// actionInvalidFstringReplacementField8 runs the InvalidFstringReplacementField8 action.
func actionInvalidFstringReplacementField8(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidFstringReplacementField8", p, args)
}

// actionInvalidFstringReplacementField9 runs the InvalidFstringReplacementField9 action.
func actionInvalidFstringReplacementField9(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidFstringReplacementField9", p, args)
}

// actionInvalidGroup0 runs the InvalidGroup0 action.
func actionInvalidGroup0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidGroup0", p, args)
}

// actionInvalidGroup1 runs the InvalidGroup1 action.
func actionInvalidGroup1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidGroup1", p, args)
}

// actionInvalidIfExpression0 runs the InvalidIfExpression0 action.
func actionInvalidIfExpression0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidIfExpression0", p, args)
}

// actionInvalidIfExpression1 runs the InvalidIfExpression1 action.
func actionInvalidIfExpression1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidIfExpression1", p, args)
}

// actionInvalidIfStmt0 runs the InvalidIfStmt0 action.
func actionInvalidIfStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidIfStmt0", p, args)
}

// actionInvalidIfStmt1 runs the InvalidIfStmt1 action.
func actionInvalidIfStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidIfStmt1", p, args)
}

// actionInvalidImport0 runs the InvalidImport0 action.
func actionInvalidImport0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidImport0", p, args)
}

// actionInvalidImport1 runs the InvalidImport1 action.
func actionInvalidImport1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidImport1", p, args)
}

// actionInvalidImportFrom0 runs the InvalidImportFrom0 action.
func actionInvalidImportFrom0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidImportFrom0", p, args)
}

// actionInvalidImportFromAsName0 runs the InvalidImportFromAsName0 action.
func actionInvalidImportFromAsName0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidImportFromAsName0", p, args)
}

// actionInvalidImportFromTargets0 runs the InvalidImportFromTargets0 action.
func actionInvalidImportFromTargets0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidImportFromTargets0", p, args)
}

// actionInvalidImportFromTargets1 runs the InvalidImportFromTargets1 action.
func actionInvalidImportFromTargets1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidImportFromTargets1", p, args)
}

// actionInvalidKvpair0 runs the InvalidKvpair0 action.
func actionInvalidKvpair0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidKvpair0", p, args)
}

// actionInvalidKvpair1 runs the InvalidKvpair1 action.
func actionInvalidKvpair1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidKvpair1", p, args)
}

// actionInvalidKvpair2 runs the InvalidKvpair2 action.
func actionInvalidKvpair2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidKvpair2", p, args)
}

// actionInvalidKvpair3 runs the InvalidKvpair3 action.
func actionInvalidKvpair3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidKvpair3", p, args)
}

// actionInvalidKvpairUnpacking0 runs the InvalidKvpairUnpacking0 action.
func actionInvalidKvpairUnpacking0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidKvpairUnpacking0", p, args)
}

// actionInvalidKvpairUnpacking1 runs the InvalidKvpairUnpacking1 action.
func actionInvalidKvpairUnpacking1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidKvpairUnpacking1", p, args)
}

// actionInvalidKvpairUnpacking2 runs the InvalidKvpairUnpacking2 action.
func actionInvalidKvpairUnpacking2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidKvpairUnpacking2", p, args)
}

// actionInvalidKvpairUnpacking3 runs the InvalidKvpairUnpacking3 action.
func actionInvalidKvpairUnpacking3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidKvpairUnpacking3", p, args)
}

// actionInvalidKvpairUnpacking4 runs the InvalidKvpairUnpacking4 action.
func actionInvalidKvpairUnpacking4(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidKvpairUnpacking4", p, args)
}

// actionInvalidKwarg0 runs the InvalidKwarg0 action.
func actionInvalidKwarg0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidKwarg0", p, args)
}

// actionInvalidKwarg1 runs the InvalidKwarg1 action.
func actionInvalidKwarg1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidKwarg1", p, args)
}

// actionInvalidKwarg2 runs the InvalidKwarg2 action.
func actionInvalidKwarg2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidKwarg2", p, args)
}

// actionInvalidKwarg3 runs the InvalidKwarg3 action.
func actionInvalidKwarg3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidKwarg3", p, args)
}

// actionInvalidKwds0 runs the InvalidKwds0 action.
func actionInvalidKwds0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidKwds0", p, args)
}

// actionInvalidKwds1 runs the InvalidKwds1 action.
func actionInvalidKwds1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidKwds1", p, args)
}

// actionInvalidKwds2 runs the InvalidKwds2 action.
func actionInvalidKwds2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidKwds2", p, args)
}

// actionInvalidLambdaKwds0 runs the InvalidLambdaKwds0 action.
func actionInvalidLambdaKwds0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidLambdaKwds0", p, args)
}

// actionInvalidLambdaKwds1 runs the InvalidLambdaKwds1 action.
func actionInvalidLambdaKwds1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidLambdaKwds1", p, args)
}

// actionInvalidLambdaKwds2 runs the InvalidLambdaKwds2 action.
func actionInvalidLambdaKwds2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidLambdaKwds2", p, args)
}

// actionInvalidLambdaParameters0 runs the InvalidLambdaParameters0 action.
func actionInvalidLambdaParameters0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidLambdaParameters0", p, args)
}

// actionInvalidLambdaParameters1 runs the InvalidLambdaParameters1 action.
func actionInvalidLambdaParameters1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidLambdaParameters1", p, args)
}

// actionInvalidLambdaParameters2 runs the InvalidLambdaParameters2 action.
func actionInvalidLambdaParameters2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidLambdaParameters2", p, args)
}

// actionInvalidLambdaParameters3 runs the InvalidLambdaParameters3 action.
func actionInvalidLambdaParameters3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidLambdaParameters3", p, args)
}

// actionInvalidLambdaParameters4 runs the InvalidLambdaParameters4 action.
func actionInvalidLambdaParameters4(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidLambdaParameters4", p, args)
}

// actionInvalidLambdaParameters5 runs the InvalidLambdaParameters5 action.
func actionInvalidLambdaParameters5(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidLambdaParameters5", p, args)
}

// actionInvalidLambdaParametersHelper0 runs the InvalidLambdaParametersHelper0 action.
func actionInvalidLambdaParametersHelper0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidLambdaParametersHelper0", p, args)
}

// actionInvalidLambdaStarEtc0 runs the InvalidLambdaStarEtc0 action.
func actionInvalidLambdaStarEtc0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidLambdaStarEtc0", p, args)
}

// actionInvalidLambdaStarEtc1 runs the InvalidLambdaStarEtc1 action.
func actionInvalidLambdaStarEtc1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidLambdaStarEtc1", p, args)
}

// actionInvalidLambdaStarEtc2 runs the InvalidLambdaStarEtc2 action.
func actionInvalidLambdaStarEtc2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidLambdaStarEtc2", p, args)
}

// actionInvalidLegacyExpression0 runs the InvalidLegacyExpression0 action.
func actionInvalidLegacyExpression0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidLegacyExpression0", p, args)
}

// actionInvalidMappingPattern0 runs the InvalidMappingPattern0 action.
func actionInvalidMappingPattern0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidMappingPattern0", p, args)
}

// actionInvalidMatchStmt0 runs the InvalidMatchStmt0 action.
func actionInvalidMatchStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidMatchStmt0", p, args)
}

// actionInvalidMatchStmt1 runs the InvalidMatchStmt1 action.
func actionInvalidMatchStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidMatchStmt1", p, args)
}

// actionInvalidMatchStmt2 runs the InvalidMatchStmt2 action.
func actionInvalidMatchStmt2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidMatchStmt2", p, args)
}

// actionInvalidNamedExpression0 runs the InvalidNamedExpression0 action.
func actionInvalidNamedExpression0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidNamedExpression0", p, args)
}

// actionInvalidNamedExpression1 runs the InvalidNamedExpression1 action.
func actionInvalidNamedExpression1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidNamedExpression1", p, args)
}

// actionInvalidNamedExpression2 runs the InvalidNamedExpression2 action.
func actionInvalidNamedExpression2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidNamedExpression2", p, args)
}

// actionInvalidNoteq0 runs the InvalidNoteq0 action.
func actionInvalidNoteq0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidNoteq0", p, args)
}

// actionInvalidParameters0 runs the InvalidParameters0 action.
func actionInvalidParameters0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidParameters0", p, args)
}

// actionInvalidParameters1 runs the InvalidParameters1 action.
func actionInvalidParameters1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidParameters1", p, args)
}

// actionInvalidParameters2 runs the InvalidParameters2 action.
func actionInvalidParameters2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidParameters2", p, args)
}

// actionInvalidParameters3 runs the InvalidParameters3 action.
func actionInvalidParameters3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidParameters3", p, args)
}

// actionInvalidParameters4 runs the InvalidParameters4 action.
func actionInvalidParameters4(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidParameters4", p, args)
}

// actionInvalidParameters5 runs the InvalidParameters5 action.
func actionInvalidParameters5(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidParameters5", p, args)
}

// actionInvalidParametersHelper0 runs the InvalidParametersHelper0 action.
func actionInvalidParametersHelper0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidParametersHelper0", p, args)
}

// actionInvalidRaiseStmt0 runs the InvalidRaiseStmt0 action.
func actionInvalidRaiseStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidRaiseStmt0", p, args)
}

// actionInvalidRaiseStmt1 runs the InvalidRaiseStmt1 action.
func actionInvalidRaiseStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidRaiseStmt1", p, args)
}

// actionInvalidStarEtc0 runs the InvalidStarEtc0 action.
func actionInvalidStarEtc0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidStarEtc0", p, args)
}

// actionInvalidStarEtc1 runs the InvalidStarEtc1 action.
func actionInvalidStarEtc1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidStarEtc1", p, args)
}

// actionInvalidStarEtc2 runs the InvalidStarEtc2 action.
func actionInvalidStarEtc2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidStarEtc2", p, args)
}

// actionInvalidStarEtc3 runs the InvalidStarEtc3 action.
func actionInvalidStarEtc3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidStarEtc3", p, args)
}

// actionInvalidStarredExpression0 runs the InvalidStarredExpression0 action.
func actionInvalidStarredExpression0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidStarredExpression0", p, args)
}

// actionInvalidStarredExpressionUnpacking0 runs the InvalidStarredExpressionUnpacking0 action.
func actionInvalidStarredExpressionUnpacking0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidStarredExpressionUnpacking0", p, args)
}

// actionInvalidStarredExpressionUnpacking1 runs the InvalidStarredExpressionUnpacking1 action.
func actionInvalidStarredExpressionUnpacking1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidStarredExpressionUnpacking1", p, args)
}

// actionInvalidStarredExpressionUnpackingSequence0 runs the InvalidStarredExpressionUnpackingSequence0 action.
func actionInvalidStarredExpressionUnpackingSequence0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidStarredExpressionUnpackingSequence0", p, args)
}

// actionInvalidStringTstringConcat0 runs the InvalidStringTstringConcat0 action.
func actionInvalidStringTstringConcat0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidStringTstringConcat0", p, args)
}

// actionInvalidStringTstringConcat1 runs the InvalidStringTstringConcat1 action.
func actionInvalidStringTstringConcat1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidStringTstringConcat1", p, args)
}

// actionInvalidTryStmt0 runs the InvalidTryStmt0 action.
func actionInvalidTryStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTryStmt0", p, args)
}

// actionInvalidTryStmt1 runs the InvalidTryStmt1 action.
func actionInvalidTryStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTryStmt1", p, args)
}

// actionInvalidTryStmt2 runs the InvalidTryStmt2 action.
func actionInvalidTryStmt2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTryStmt2", p, args)
}

// actionInvalidTryStmt3 runs the InvalidTryStmt3 action.
func actionInvalidTryStmt3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTryStmt3", p, args)
}

// actionInvalidTstringConversionCharacter0 runs the InvalidTstringConversionCharacter0 action.
func actionInvalidTstringConversionCharacter0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTstringConversionCharacter0", p, args)
}

// actionInvalidTstringConversionCharacter1 runs the InvalidTstringConversionCharacter1 action.
func actionInvalidTstringConversionCharacter1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTstringConversionCharacter1", p, args)
}

// actionInvalidTstringReplacementField0 runs the InvalidTstringReplacementField0 action.
func actionInvalidTstringReplacementField0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTstringReplacementField0", p, args)
}

// actionInvalidTstringReplacementField1 runs the InvalidTstringReplacementField1 action.
func actionInvalidTstringReplacementField1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTstringReplacementField1", p, args)
}

// actionInvalidTstringReplacementField10 runs the InvalidTstringReplacementField10 action.
func actionInvalidTstringReplacementField10(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTstringReplacementField10", p, args)
}

// actionInvalidTstringReplacementField2 runs the InvalidTstringReplacementField2 action.
func actionInvalidTstringReplacementField2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTstringReplacementField2", p, args)
}

// actionInvalidTstringReplacementField3 runs the InvalidTstringReplacementField3 action.
func actionInvalidTstringReplacementField3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTstringReplacementField3", p, args)
}

// actionInvalidTstringReplacementField4 runs the InvalidTstringReplacementField4 action.
func actionInvalidTstringReplacementField4(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTstringReplacementField4", p, args)
}

// actionInvalidTstringReplacementField5 runs the InvalidTstringReplacementField5 action.
func actionInvalidTstringReplacementField5(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTstringReplacementField5", p, args)
}

// actionInvalidTstringReplacementField6 runs the InvalidTstringReplacementField6 action.
func actionInvalidTstringReplacementField6(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTstringReplacementField6", p, args)
}

// actionInvalidTstringReplacementField8 runs the InvalidTstringReplacementField8 action.
func actionInvalidTstringReplacementField8(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTstringReplacementField8", p, args)
}

// actionInvalidTstringReplacementField9 runs the InvalidTstringReplacementField9 action.
func actionInvalidTstringReplacementField9(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTstringReplacementField9", p, args)
}

// actionInvalidTypeParam0 runs the InvalidTypeParam0 action.
func actionInvalidTypeParam0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTypeParam0", p, args)
}

// actionInvalidTypeParam1 runs the InvalidTypeParam1 action.
func actionInvalidTypeParam1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTypeParam1", p, args)
}

// actionInvalidTypeParams0 runs the InvalidTypeParams0 action.
func actionInvalidTypeParams0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidTypeParams0", p, args)
}

// actionInvalidWhileStmt0 runs the InvalidWhileStmt0 action.
func actionInvalidWhileStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidWhileStmt0", p, args)
}

// actionInvalidWhileStmt1 runs the InvalidWhileStmt1 action.
func actionInvalidWhileStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidWhileStmt1", p, args)
}

// actionInvalidWithItem0 runs the InvalidWithItem0 action.
func actionInvalidWithItem0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidWithItem0", p, args)
}

// actionInvalidWithStmt0 runs the InvalidWithStmt0 action.
func actionInvalidWithStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidWithStmt0", p, args)
}

// actionInvalidWithStmt1 runs the InvalidWithStmt1 action.
func actionInvalidWithStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidWithStmt1", p, args)
}

// actionInvalidWithStmt2 runs the InvalidWithStmt2 action.
func actionInvalidWithStmt2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidWithStmt2", p, args)
}

// actionInvalidWithStmtIndent0 runs the InvalidWithStmtIndent0 action.
func actionInvalidWithStmtIndent0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidWithStmtIndent0", p, args)
}

// actionInvalidWithStmtIndent1 runs the InvalidWithStmtIndent1 action.
func actionInvalidWithStmtIndent1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("InvalidWithStmtIndent1", p, args)
}

// actionInversion0 runs the Inversion0 action.
func actionInversion0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Inversion0", p, args)
}

// actionIsBitwiseOr0 runs the IsBitwiseOr0 action.
func actionIsBitwiseOr0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("IsBitwiseOr0", p, args)
}

// actionIsnotBitwiseOr0 runs the IsnotBitwiseOr0 action.
func actionIsnotBitwiseOr0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("IsnotBitwiseOr0", p, args)
}

// actionKeyValuePattern0 runs the KeyValuePattern0 action.
func actionKeyValuePattern0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("KeyValuePattern0", p, args)
}

// actionKeywordPattern0 runs the KeywordPattern0 action.
func actionKeywordPattern0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("KeywordPattern0", p, args)
}

// actionKvpair0 runs the Kvpair0 action.
func actionKvpair0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Kvpair0", p, args)
}

// actionKwargOrDoubleStarred1 runs the KwargOrDoubleStarred1 action.
func actionKwargOrDoubleStarred1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("KwargOrDoubleStarred1", p, args)
}

// actionKwargOrDoubleStarred2 runs the KwargOrDoubleStarred2 action.
func actionKwargOrDoubleStarred2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("KwargOrDoubleStarred2", p, args)
}

// actionKwargOrStarred1 runs the KwargOrStarred1 action.
func actionKwargOrStarred1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("KwargOrStarred1", p, args)
}

// actionKwargOrStarred2 runs the KwargOrStarred2 action.
func actionKwargOrStarred2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("KwargOrStarred2", p, args)
}

// actionKwargs0 runs the Kwargs0 action.
func actionKwargs0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Kwargs0", p, args)
}

// actionLambdaParam0 runs the LambdaParam0 action.
func actionLambdaParam0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LambdaParam0", p, args)
}

// actionLambdaParamMaybeDefault0 runs the LambdaParamMaybeDefault0 action.
func actionLambdaParamMaybeDefault0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LambdaParamMaybeDefault0", p, args)
}

// actionLambdaParamMaybeDefault1 runs the LambdaParamMaybeDefault1 action.
func actionLambdaParamMaybeDefault1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LambdaParamMaybeDefault1", p, args)
}

// actionLambdaParamWithDefault0 runs the LambdaParamWithDefault0 action.
func actionLambdaParamWithDefault0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LambdaParamWithDefault0", p, args)
}

// actionLambdaParamWithDefault1 runs the LambdaParamWithDefault1 action.
func actionLambdaParamWithDefault1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LambdaParamWithDefault1", p, args)
}

// actionLambdaParameters0 runs the LambdaParameters0 action.
func actionLambdaParameters0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LambdaParameters0", p, args)
}

// actionLambdaParameters1 runs the LambdaParameters1 action.
func actionLambdaParameters1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LambdaParameters1", p, args)
}

// actionLambdaParameters2 runs the LambdaParameters2 action.
func actionLambdaParameters2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LambdaParameters2", p, args)
}

// actionLambdaParameters3 runs the LambdaParameters3 action.
func actionLambdaParameters3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LambdaParameters3", p, args)
}

// actionLambdaParameters4 runs the LambdaParameters4 action.
func actionLambdaParameters4(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LambdaParameters4", p, args)
}

// actionLambdaSlashWithDefault0 runs the LambdaSlashWithDefault0 action.
func actionLambdaSlashWithDefault0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LambdaSlashWithDefault0", p, args)
}

// actionLambdaSlashWithDefault1 runs the LambdaSlashWithDefault1 action.
func actionLambdaSlashWithDefault1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LambdaSlashWithDefault1", p, args)
}

// actionLambdaStarEtc1 runs the LambdaStarEtc1 action.
func actionLambdaStarEtc1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LambdaStarEtc1", p, args)
}

// actionLambdaStarEtc2 runs the LambdaStarEtc2 action.
func actionLambdaStarEtc2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LambdaStarEtc2", p, args)
}

// actionLambdaStarEtc3 runs the LambdaStarEtc3 action.
func actionLambdaStarEtc3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LambdaStarEtc3", p, args)
}

// actionLambdef0 runs the Lambdef0 action.
func actionLambdef0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Lambdef0", p, args)
}

// actionList0 runs the List0 action.
func actionList0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("List0", p, args)
}

// actionListcomp0 runs the Listcomp0 action.
func actionListcomp0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Listcomp0", p, args)
}

// actionLiteralExpr3 runs the LiteralExpr3 action.
func actionLiteralExpr3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LiteralExpr3", p, args)
}

// actionLiteralExpr4 runs the LiteralExpr4 action.
func actionLiteralExpr4(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LiteralExpr4", p, args)
}

// actionLiteralExpr5 runs the LiteralExpr5 action.
func actionLiteralExpr5(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LiteralExpr5", p, args)
}

// actionLiteralPattern0 runs the LiteralPattern0 action.
func actionLiteralPattern0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LiteralPattern0", p, args)
}

// actionLiteralPattern1 runs the LiteralPattern1 action.
func actionLiteralPattern1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LiteralPattern1", p, args)
}

// actionLiteralPattern2 runs the LiteralPattern2 action.
func actionLiteralPattern2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LiteralPattern2", p, args)
}

// actionLiteralPattern3 runs the LiteralPattern3 action.
func actionLiteralPattern3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LiteralPattern3", p, args)
}

// actionLiteralPattern4 runs the LiteralPattern4 action.
func actionLiteralPattern4(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LiteralPattern4", p, args)
}

// actionLiteralPattern5 runs the LiteralPattern5 action.
func actionLiteralPattern5(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LiteralPattern5", p, args)
}

// actionLtBitwiseOr0 runs the LtBitwiseOr0 action.
func actionLtBitwiseOr0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LtBitwiseOr0", p, args)
}

// actionLteBitwiseOr0 runs the LteBitwiseOr0 action.
func actionLteBitwiseOr0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("LteBitwiseOr0", p, args)
}

// actionMappingPattern0 runs the MappingPattern0 action.
func actionMappingPattern0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("MappingPattern0", p, args)
}

// actionMappingPattern1 runs the MappingPattern1 action.
func actionMappingPattern1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("MappingPattern1", p, args)
}

// actionMappingPattern2 runs the MappingPattern2 action.
func actionMappingPattern2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("MappingPattern2", p, args)
}

// actionMappingPattern3 runs the MappingPattern3 action.
func actionMappingPattern3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("MappingPattern3", p, args)
}

// actionMatchStmt0 runs the MatchStmt0 action.
func actionMatchStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("MatchStmt0", p, args)
}

// actionNonlocalStmt0 runs the NonlocalStmt0 action.
func actionNonlocalStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("NonlocalStmt0", p, args)
}

// actionNoteqBitwiseOr0 runs the NoteqBitwiseOr0 action.
func actionNoteqBitwiseOr0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("NoteqBitwiseOr0", p, args)
}

// actionNotinBitwiseOr0 runs the NotinBitwiseOr0 action.
func actionNotinBitwiseOr0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("NotinBitwiseOr0", p, args)
}

// actionOpenSequencePattern0 runs the OpenSequencePattern0 action.
func actionOpenSequencePattern0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("OpenSequencePattern0", p, args)
}

// actionOrPattern0 runs the OrPattern0 action.
func actionOrPattern0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("OrPattern0", p, args)
}

// actionParam0 runs the Param0 action.
func actionParam0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Param0", p, args)
}

// actionParamMaybeDefault0 runs the ParamMaybeDefault0 action.
func actionParamMaybeDefault0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ParamMaybeDefault0", p, args)
}

// actionParamMaybeDefault1 runs the ParamMaybeDefault1 action.
func actionParamMaybeDefault1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ParamMaybeDefault1", p, args)
}

// actionParamNoDefault0 runs the ParamNoDefault0 action.
func actionParamNoDefault0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ParamNoDefault0", p, args)
}

// actionParamNoDefault1 runs the ParamNoDefault1 action.
func actionParamNoDefault1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ParamNoDefault1", p, args)
}

// actionParamNoDefaultStarAnnotation0 runs the ParamNoDefaultStarAnnotation0 action.
func actionParamNoDefaultStarAnnotation0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ParamNoDefaultStarAnnotation0", p, args)
}

// actionParamNoDefaultStarAnnotation1 runs the ParamNoDefaultStarAnnotation1 action.
func actionParamNoDefaultStarAnnotation1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ParamNoDefaultStarAnnotation1", p, args)
}

// actionParamStarAnnotation0 runs the ParamStarAnnotation0 action.
func actionParamStarAnnotation0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ParamStarAnnotation0", p, args)
}

// actionParamWithDefault0 runs the ParamWithDefault0 action.
func actionParamWithDefault0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ParamWithDefault0", p, args)
}

// actionParamWithDefault1 runs the ParamWithDefault1 action.
func actionParamWithDefault1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ParamWithDefault1", p, args)
}

// actionParameters0 runs the Parameters0 action.
func actionParameters0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Parameters0", p, args)
}

// actionParameters1 runs the Parameters1 action.
func actionParameters1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Parameters1", p, args)
}

// actionParameters2 runs the Parameters2 action.
func actionParameters2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Parameters2", p, args)
}

// actionParameters3 runs the Parameters3 action.
func actionParameters3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Parameters3", p, args)
}

// actionParameters4 runs the Parameters4 action.
func actionParameters4(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Parameters4", p, args)
}

// actionPassStmt0 runs the PassStmt0 action.
func actionPassStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("PassStmt0", p, args)
}

// actionPatternCaptureTarget0 runs the PatternCaptureTarget0 action.
func actionPatternCaptureTarget0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("PatternCaptureTarget0", p, args)
}

// actionPatterns0 runs the Patterns0 action.
func actionPatterns0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Patterns0", p, args)
}

// actionPower0 runs the Power0 action.
func actionPower0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Power0", p, args)
}

// actionPrimary0 runs the Primary0 action.
func actionPrimary0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Primary0", p, args)
}

// actionPrimary1 runs the Primary1 action.
func actionPrimary1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Primary1", p, args)
}

// actionPrimary2 runs the Primary2 action.
func actionPrimary2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Primary2", p, args)
}

// actionPrimary3 runs the Primary3 action.
func actionPrimary3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Primary3", p, args)
}

// actionRaiseStmt0 runs the RaiseStmt0 action.
func actionRaiseStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("RaiseStmt0", p, args)
}

// actionRaiseStmt2 runs the RaiseStmt2 action.
func actionRaiseStmt2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("RaiseStmt2", p, args)
}

// actionRaiseStmt3 runs the RaiseStmt3 action.
func actionRaiseStmt3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("RaiseStmt3", p, args)
}

// actionRealNumber0 runs the RealNumber0 action.
func actionRealNumber0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("RealNumber0", p, args)
}

// actionReturnStmt0 runs the ReturnStmt0 action.
func actionReturnStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ReturnStmt0", p, args)
}

// actionSequencePattern0 runs the SequencePattern0 action.
func actionSequencePattern0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("SequencePattern0", p, args)
}

// actionSequencePattern1 runs the SequencePattern1 action.
func actionSequencePattern1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("SequencePattern1", p, args)
}

// actionSet0 runs the Set0 action.
func actionSet0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Set0", p, args)
}

// actionSetcomp0 runs the Setcomp0 action.
func actionSetcomp0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Setcomp0", p, args)
}

// actionShiftExpr0 runs the ShiftExpr0 action.
func actionShiftExpr0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ShiftExpr0", p, args)
}

// actionShiftExpr1 runs the ShiftExpr1 action.
func actionShiftExpr1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ShiftExpr1", p, args)
}

// actionSignedNumber1 runs the SignedNumber1 action.
func actionSignedNumber1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("SignedNumber1", p, args)
}

// actionSignedNumber2 runs the SignedNumber2 action.
func actionSignedNumber2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("SignedNumber2", p, args)
}

// actionSignedRealNumber1 runs the SignedRealNumber1 action.
func actionSignedRealNumber1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("SignedRealNumber1", p, args)
}

// actionSignedRealNumber2 runs the SignedRealNumber2 action.
func actionSignedRealNumber2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("SignedRealNumber2", p, args)
}

// actionSimpleStmt3 runs the SimpleStmt3 action.
func actionSimpleStmt3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("SimpleStmt3", p, args)
}

// actionSimpleStmts0 runs the SimpleStmts0 action.
func actionSimpleStmts0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("SimpleStmts0", p, args)
}

// actionSingleCompoundStmt0 runs the SingleCompoundStmt0 action.
func actionSingleCompoundStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("SingleCompoundStmt0", p, args)
}

// actionSingleSubscriptAttributeTarget0 runs the SingleSubscriptAttributeTarget0 action.
func actionSingleSubscriptAttributeTarget0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("SingleSubscriptAttributeTarget0", p, args)
}

// actionSingleSubscriptAttributeTarget1 runs the SingleSubscriptAttributeTarget1 action.
func actionSingleSubscriptAttributeTarget1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("SingleSubscriptAttributeTarget1", p, args)
}

// actionSingleTarget1 runs the SingleTarget1 action.
func actionSingleTarget1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("SingleTarget1", p, args)
}

// actionSlashWithDefault0 runs the SlashWithDefault0 action.
func actionSlashWithDefault0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("SlashWithDefault0", p, args)
}

// actionSlashWithDefault1 runs the SlashWithDefault1 action.
func actionSlashWithDefault1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("SlashWithDefault1", p, args)
}

// actionSlice0 runs the Slice0 action.
func actionSlice0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Slice0", p, args)
}

// actionSlices1 runs the Slices1 action.
func actionSlices1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Slices1", p, args)
}

// actionStarAtom0 runs the StarAtom0 action.
func actionStarAtom0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarAtom0", p, args)
}

// actionStarAtom1 runs the StarAtom1 action.
func actionStarAtom1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarAtom1", p, args)
}

// actionStarAtom2 runs the StarAtom2 action.
func actionStarAtom2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarAtom2", p, args)
}

// actionStarAtom3 runs the StarAtom3 action.
func actionStarAtom3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarAtom3", p, args)
}

// actionStarEtc1 runs the StarEtc1 action.
func actionStarEtc1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarEtc1", p, args)
}

// actionStarEtc2 runs the StarEtc2 action.
func actionStarEtc2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarEtc2", p, args)
}

// actionStarEtc3 runs the StarEtc3 action.
func actionStarEtc3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarEtc3", p, args)
}

// actionStarEtc4 runs the StarEtc4 action.
func actionStarEtc4(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarEtc4", p, args)
}

// actionStarExpression0 runs the StarExpression0 action.
func actionStarExpression0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarExpression0", p, args)
}

// actionStarExpressions0 runs the StarExpressions0 action.
func actionStarExpressions0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarExpressions0", p, args)
}

// actionStarExpressions1 runs the StarExpressions1 action.
func actionStarExpressions1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarExpressions1", p, args)
}

// actionStarNamedExpression0 runs the StarNamedExpression0 action.
func actionStarNamedExpression0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarNamedExpression0", p, args)
}

// actionStarPattern0 runs the StarPattern0 action.
func actionStarPattern0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarPattern0", p, args)
}

// actionStarPattern1 runs the StarPattern1 action.
func actionStarPattern1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarPattern1", p, args)
}

// actionStarTarget0 runs the StarTarget0 action.
func actionStarTarget0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarTarget0", p, args)
}

// actionStarTargets1 runs the StarTargets1 action.
func actionStarTargets1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarTargets1", p, args)
}

// actionStarTargetsTupleSeq0 runs the StarTargetsTupleSeq0 action.
func actionStarTargetsTupleSeq0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarTargetsTupleSeq0", p, args)
}

// actionStarTargetsTupleSeq1 runs the StarTargetsTupleSeq1 action.
func actionStarTargetsTupleSeq1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarTargetsTupleSeq1", p, args)
}

// actionStarredExpression1 runs the StarredExpression1 action.
func actionStarredExpression1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StarredExpression1", p, args)
}

// actionStatement0 runs the Statement0 action.
func actionStatement0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Statement0", p, args)
}

// actionStatementNewline2 runs the StatementNewline2 action.
func actionStatementNewline2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StatementNewline2", p, args)
}

// actionStatementNewline3 runs the StatementNewline3 action.
func actionStatementNewline3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("StatementNewline3", p, args)
}

// actionStatements0 runs the Statements0 action.
func actionStatements0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Statements0", p, args)
}

// actionString0 runs the String0 action.
func actionString0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("String0", p, args)
}

// actionStrings1 runs the Strings1 action.
func actionStrings1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Strings1", p, args)
}

// actionStrings2 runs the Strings2 action.
func actionStrings2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Strings2", p, args)
}

// actionSubjectExpr0 runs the SubjectExpr0 action.
func actionSubjectExpr0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("SubjectExpr0", p, args)
}

// actionSum0 runs the Sum0 action.
func actionSum0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Sum0", p, args)
}

// actionSum1 runs the Sum1 action.
func actionSum1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Sum1", p, args)
}

// actionTPrimary0 runs the TPrimary0 action.
func actionTPrimary0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TPrimary0", p, args)
}

// actionTPrimary1 runs the TPrimary1 action.
func actionTPrimary1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TPrimary1", p, args)
}

// actionTPrimary2 runs the TPrimary2 action.
func actionTPrimary2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TPrimary2", p, args)
}

// actionTPrimary3 runs the TPrimary3 action.
func actionTPrimary3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TPrimary3", p, args)
}

// actionTargetWithStarAtom0 runs the TargetWithStarAtom0 action.
func actionTargetWithStarAtom0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TargetWithStarAtom0", p, args)
}

// actionTargetWithStarAtom1 runs the TargetWithStarAtom1 action.
func actionTargetWithStarAtom1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TargetWithStarAtom1", p, args)
}

// actionTerm0 runs the Term0 action.
func actionTerm0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Term0", p, args)
}

// actionTerm1 runs the Term1 action.
func actionTerm1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Term1", p, args)
}

// actionTerm2 runs the Term2 action.
func actionTerm2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Term2", p, args)
}

// actionTerm3 runs the Term3 action.
func actionTerm3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Term3", p, args)
}

// actionTerm4 runs the Term4 action.
func actionTerm4(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Term4", p, args)
}

// actionTmp640 runs the Tmp640 action.
func actionTmp640(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Tmp640", p, args)
}

// actionTmp840 runs the Tmp840 action.
func actionTmp840(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Tmp840", p, args)
}

// actionTryStmt1 runs the TryStmt1 action.
func actionTryStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TryStmt1", p, args)
}

// actionTryStmt2 runs the TryStmt2 action.
func actionTryStmt2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TryStmt2", p, args)
}

// actionTryStmt3 runs the TryStmt3 action.
func actionTryStmt3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TryStmt3", p, args)
}

// actionTstring0 runs the Tstring0 action.
func actionTstring0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Tstring0", p, args)
}

// actionTstringFormatSpec0 runs the TstringFormatSpec0 action.
func actionTstringFormatSpec0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TstringFormatSpec0", p, args)
}

// actionTstringFormatSpecReplacementField0 runs the TstringFormatSpecReplacementField0 action.
func actionTstringFormatSpecReplacementField0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TstringFormatSpecReplacementField0", p, args)
}

// actionTstringFullFormatSpec0 runs the TstringFullFormatSpec0 action.
func actionTstringFullFormatSpec0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TstringFullFormatSpec0", p, args)
}

// actionTstringMiddle1 runs the TstringMiddle1 action.
func actionTstringMiddle1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TstringMiddle1", p, args)
}

// actionTstringReplacementField0 runs the TstringReplacementField0 action.
func actionTstringReplacementField0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TstringReplacementField0", p, args)
}

// actionTuple0 runs the Tuple0 action.
func actionTuple0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("Tuple0", p, args)
}

// actionTypeAlias0 runs the TypeAlias0 action.
func actionTypeAlias0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TypeAlias0", p, args)
}

// actionTypeExpressions0 runs the TypeExpressions0 action.
func actionTypeExpressions0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TypeExpressions0", p, args)
}

// actionTypeExpressions1 runs the TypeExpressions1 action.
func actionTypeExpressions1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TypeExpressions1", p, args)
}

// actionTypeExpressions2 runs the TypeExpressions2 action.
func actionTypeExpressions2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TypeExpressions2", p, args)
}

// actionTypeExpressions3 runs the TypeExpressions3 action.
func actionTypeExpressions3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TypeExpressions3", p, args)
}

// actionTypeExpressions4 runs the TypeExpressions4 action.
func actionTypeExpressions4(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TypeExpressions4", p, args)
}

// actionTypeExpressions5 runs the TypeExpressions5 action.
func actionTypeExpressions5(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TypeExpressions5", p, args)
}

// actionTypeParam0 runs the TypeParam0 action.
func actionTypeParam0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TypeParam0", p, args)
}

// actionTypeParam2 runs the TypeParam2 action.
func actionTypeParam2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TypeParam2", p, args)
}

// actionTypeParam3 runs the TypeParam3 action.
func actionTypeParam3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TypeParam3", p, args)
}

// actionTypeParamDefault0 runs the TypeParamDefault0 action.
func actionTypeParamDefault0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TypeParamDefault0", p, args)
}

// actionTypeParamStarredDefault0 runs the TypeParamStarredDefault0 action.
func actionTypeParamStarredDefault0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TypeParamStarredDefault0", p, args)
}

// actionTypeParams1 runs the TypeParams1 action.
func actionTypeParams1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("TypeParams1", p, args)
}

// actionValuePattern0 runs the ValuePattern0 action.
func actionValuePattern0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("ValuePattern0", p, args)
}

// actionWhileStmt1 runs the WhileStmt1 action.
func actionWhileStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("WhileStmt1", p, args)
}

// actionWildcardPattern0 runs the WildcardPattern0 action.
func actionWildcardPattern0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("WildcardPattern0", p, args)
}

// actionWithItem0 runs the WithItem0 action.
func actionWithItem0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("WithItem0", p, args)
}

// actionWithItem2 runs the WithItem2 action.
func actionWithItem2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("WithItem2", p, args)
}

// actionWithStmt1 runs the WithStmt1 action.
func actionWithStmt1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("WithStmt1", p, args)
}

// actionWithStmt2 runs the WithStmt2 action.
func actionWithStmt2(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("WithStmt2", p, args)
}

// actionWithStmt3 runs the WithStmt3 action.
func actionWithStmt3(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("WithStmt3", p, args)
}

// actionWithStmt4 runs the WithStmt4 action.
func actionWithStmt4(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("WithStmt4", p, args)
}

// actionYieldExpr0 runs the YieldExpr0 action.
func actionYieldExpr0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("YieldExpr0", p, args)
}

// actionYieldExpr1 runs the YieldExpr1 action.
func actionYieldExpr1(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("YieldExpr1", p, args)
}

// actionYieldStmt0 runs the YieldStmt0 action.
func actionYieldStmt0(p *pegenrt.Parser, args ...any) any {
	return runPegenAction("YieldStmt0", p, args)
}
