// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pytypes

// PEP 654 exception groups: subgroup, split, derive, the except* matching
// helper and the reraising-star helper used by the VM's PREP_RERAISE_STAR
// opcode. The constructor and validation live in internal/pytypes/exception.go (phase 3);
// this file adds the behaviour phase 24 owes.

import (
	"fmt"
	"reflect"
)

// egMatcherKind names how subgroup/split matches an exception tree.
type egMatcherKind uint8

const (
	// egMatchByType matches an exception against an exception class or a
	// tuple of exception classes with ExceptionGivenMatches.
	egMatchByType egMatcherKind = iota
	// egMatchByPredicate calls a user callable with the exception and uses
	// the truth value of its result.
	egMatchByPredicate
	// egMatchByInstanceIDs matches the leaf exceptions whose pointers are in
	// ids; it is the internal matcher used to project reraised groups.
	egMatchByInstanceIDs
)

// egMatcher is a parsed subgroup/split condition.
type egMatcher struct {
	kind  egMatcherKind
	value Object
	ids   map[*Exception]bool
}

// isExceptionGroup reports whether obj is an instance of BaseExceptionGroup or
// a subclass (CPython's _PyBaseExceptionGroup_Check). The type may still be
// unready during package initialisation, so IsSubtype walks the Base chain.
func isExceptionGroup(obj Object) bool {
	e, ok := obj.(*Exception)
	if !ok || e == nil || e.Base == nil {
		return false
	}
	return e.Base.IsSubtype(BaseExceptionGroup)
}

// exceptionGroupMessage returns the message attribute of an exception group.
func exceptionGroupMessage(e *Exception) String {
	if msg, ok := e.Dict.Get("message"); ok {
		if s, ok := msg.(String); ok {
			return s
		}
	}
	return ""
}

// exceptionGroupExceptions returns the tuple stored in the exceptions
// attribute of an exception group.
func exceptionGroupExceptions(e *Exception) (Tuple, error) {
	excs, ok := e.Dict.Get("exceptions")
	if !ok {
		return nil, ExceptionNewf(AttributeError, "'%s' object has no attribute 'exceptions'", e.Base.Name)
	}
	tuple, ok := excs.(Tuple)
	if !ok {
		return nil, ExceptionNewf(SystemError, "exception group exceptions is not a tuple")
	}
	return tuple, nil
}

// exceptionGroupRepr renders an exception group like CPython 3.15. When the
// original second constructor argument was a list, repr shows the current
// exceptions tuple as a list; otherwise it shows the tuple itself. Using the
// saved exceptions rather than args[1] keeps repr in sync if args changed.
func exceptionGroupRepr(e *Exception) (Object, error) {
	exceptions, err := exceptionGroupExceptions(e)
	if err != nil {
		return nil, err
	}
	message := exceptionGroupMessage(e)
	msgRepr, err := ReprAsString(message)
	if err != nil {
		return nil, err
	}
	var exceptionsRepr string
	args, _ := e.Args.(Tuple)
	if len(args) == 2 {
		if _, isList := args[1].(*List); isList {
			items := make([]Object, len(exceptions))
			copy(items, exceptions)
			exceptionsRepr, err = ReprAsString(NewListFromItems(items))
		} else {
			exceptionsRepr, err = ReprAsString(exceptions)
		}
	} else {
		exceptionsRepr, err = ReprAsString(exceptions)
	}
	if err != nil {
		return nil, err
	}
	return String(fmt.Sprintf("%s(%s, %s)", e.Base.Name, msgRepr, exceptionsRepr)), nil
}

// getMatcherType parses the condition argument of subgroup/split into a
// matcher, using CPython 3.15's exact TypeError for an invalid condition.
func getMatcherType(value Object) (egMatcher, error) {
	// A callable that is not a class is a predicate. Exception classes are
	// Type objects, so they fall through to the exception-class check.
	if _, ok := value.(I__call__); ok {
		if _, isType := value.(*Type); !isType {
			return egMatcher{kind: egMatchByPredicate, value: value}, nil
		}
	}
	if ExceptionClassCheck(value) {
		return egMatcher{kind: egMatchByType, value: value}, nil
	}
	if tuple, ok := value.(Tuple); ok {
		for _, item := range tuple {
			if !ExceptionClassCheck(item) {
				return egMatcher{}, ExceptionNewf(TypeError,
					"expected an exception type, a tuple of exception types, or a callable (other than a class)")
			}
		}
		return egMatcher{kind: egMatchByType, value: value}, nil
	}
	return egMatcher{}, ExceptionNewf(TypeError,
		"expected an exception type, a tuple of exception types, or a callable (other than a class)")
}

// egSplitMatches reports whether exc itself matches matcher.
func egSplitMatches(exc Object, matcher egMatcher) (bool, error) {
	switch matcher.kind {
	case egMatchByType:
		return ExceptionGivenMatches(exc, matcher.value), nil
	case egMatchByPredicate:
		res, err := Call(matcher.value, Tuple{exc}, StringDict{})
		if err != nil {
			return false, err
		}
		b, err := MakeBool(res)
		if err != nil {
			return false, err
		}
		return b == True, nil
	case egMatchByInstanceIDs:
		e, ok := exc.(*Exception)
		if !ok {
			return false, nil
		}
		if isExceptionGroup(e) {
			return false, nil
		}
		return matcher.ids[e], nil
	default:
		return false, nil
	}
}

// egSplitRecursive implements CPython's exceptiongroup_split_recursive. It
// returns match and rest, either of which may be nil. When constructRest is
// false rest is left nil. Full matches keep the matched exception object; a
// partial match of a group rebuilds the group with derive (through
// exceptionGroupSubset) so nested structure and message are preserved.
func egSplitRecursive(exc Object, matcher egMatcher, constructRest bool) (match, rest Object, err error) {
	isMatch, err := egSplitMatches(exc, matcher)
	if err != nil {
		return nil, nil, err
	}
	if isMatch {
		return exc, nil, nil
	}
	if !isExceptionGroup(exc) {
		if constructRest {
			return nil, exc, nil
		}
		return nil, nil, nil
	}
	eg := exc.(*Exception)
	children, err := exceptionGroupExceptions(eg)
	if err != nil {
		return nil, nil, err
	}
	var matchList []Object
	var restList []Object
	for _, child := range children {
		recMatch, recRest, err := egSplitRecursive(child, matcher, constructRest)
		if err != nil {
			return nil, nil, err
		}
		if recMatch != nil {
			matchList = append(matchList, recMatch)
		}
		if recRest != nil {
			restList = append(restList, recRest)
		}
	}
	if len(matchList) > 0 {
		match, err = exceptionGroupSubset(eg, matchList)
		if err != nil {
			return nil, nil, err
		}
	}
	if constructRest && len(restList) > 0 {
		rest, err = exceptionGroupSubset(eg, restList)
		if err != nil {
			return nil, nil, err
		}
	}
	return match, rest, nil
}

// exceptionGroupDerive is BaseExceptionGroup.derive(excs): it constructs a new
// BaseExceptionGroup with the same message and the given exceptions sequence,
// always using the public BaseExceptionGroup constructor (so a subclass
// derives a plain ExceptionGroup/BaseExceptionGroup, and the constructor's
// validation and downcast rules apply), matching CPython 3.15.
func exceptionGroupDerive(self *Exception, excs Object) (Object, error) {
	return exceptionGroupNew(BaseExceptionGroup, Tuple{exceptionGroupMessage(self), excs}, StringDict{})
}

// exceptionGroupSubset builds a group from excs with orig's metadata. It uses
// orig.derive(excs) through Python attribute lookup so a subclass override is
// honoured, requires the result to be a group, and copies traceback, context
// and cause from orig as CPython 3.15 does.
//
// Deviation from CPython 3.15: exception notes (add_note/__notes__) are not
// modelled by py.Exception, so notes are not copied.
func exceptionGroupSubset(orig *Exception, excs []Object) (Object, error) {
	if len(excs) == 0 {
		return nil, nil
	}
	deriveAttr, err := GetAttrString(orig, "derive")
	if err != nil {
		return nil, err
	}
	derivedObj, err := Call(deriveAttr, Tuple{NewListFromItems(excs)}, StringDict{})
	if err != nil {
		return nil, err
	}
	if !isExceptionGroup(derivedObj) {
		return nil, ExceptionNewf(TypeError, "derive must return an instance of BaseExceptionGroup")
	}
	derived := derivedObj.(*Exception)
	if orig.Traceback != nil && orig.Traceback != None {
		derived.Traceback = orig.Traceback
	}
	derived.Context = orig.Context
	derived.Cause = orig.Cause
	return derived, nil
}

// exceptionGroupSubgroup implements BaseExceptionGroup.subgroup(condition).
func exceptionGroupSubgroup(self *Exception, cond Object) (Object, error) {
	matcher, err := getMatcherType(cond)
	if err != nil {
		return nil, err
	}
	match, _, err := egSplitRecursive(self, matcher, false)
	if err != nil {
		return nil, err
	}
	if match == nil {
		return None, nil
	}
	return match, nil
}

// exceptionGroupSplit implements BaseExceptionGroup.split(condition), returning
// a 2-tuple of the matching and non-matching parts, each None when empty.
func exceptionGroupSplit(self *Exception, cond Object) (Object, error) {
	matcher, err := getMatcherType(cond)
	if err != nil {
		return nil, err
	}
	match, rest, err := egSplitRecursive(self, matcher, true)
	if err != nil {
		return nil, err
	}
	if match == nil {
		match = None
	}
	if rest == nil {
		rest = None
	}
	return Tuple{match, rest}, nil
}

// exceptionGroupMethodArg parses the single positional argument of a group
// method with CPython's argument-error texts.
func exceptionGroupMethodArg(name string, args Tuple, kwargs StringDict) (Object, error) {
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "BaseExceptionGroup.%s() takes no keyword arguments", name)
	}
	if len(args) != 1 {
		return nil, ExceptionNewf(TypeError, "BaseExceptionGroup.%s() takes exactly one argument (%d given)", name, len(args))
	}
	return args[0], nil
}

// exceptionGroupSubgroupMethod is the bound method implementation of subgroup.
func exceptionGroupSubgroupMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	cond, err := exceptionGroupMethodArg("subgroup", args, kwargs)
	if err != nil {
		return nil, err
	}
	return exceptionGroupSubgroup(self.(*Exception), cond)
}

// exceptionGroupSplitMethod is the bound method implementation of split.
func exceptionGroupSplitMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	cond, err := exceptionGroupMethodArg("split", args, kwargs)
	if err != nil {
		return nil, err
	}
	return exceptionGroupSplit(self.(*Exception), cond)
}

// exceptionGroupDeriveMethod is the bound method implementation of derive.
func exceptionGroupDeriveMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	excs, err := exceptionGroupMethodArg("derive", args, kwargs)
	if err != nil {
		return nil, err
	}
	return exceptionGroupDerive(self.(*Exception), excs)
}

// readonlyAttribute returns CPython 3.15's AttributeError for assigning to one
// of BaseExceptionGroup's read-only message/exceptions members.
func readonlyAttribute(name string) error {
	return ExceptionNewf(AttributeError, "readonly attribute")
}

// checkExceptStarTypeValid applies CPython 3.15's
// _PyEval_CheckExceptStarTypeValid to a CHECK_EG_MATCH handler type: every
// item must be an exception class, and an exception group class may not be
// caught by except*.
func checkExceptStarTypeValid(matchType Object) error {
	checkOne := func(item Object) error {
		if !ExceptionClassCheck(item) {
			return ExceptionNewf(TypeError,
				"catching classes that do not inherit from BaseException is not allowed")
		}
		return nil
	}
	isGroupClass := func(item Object) bool {
		t, ok := item.(*Type)
		return ok && t.IsSubtype(BaseExceptionGroup)
	}
	if tuple, ok := matchType.(Tuple); ok {
		for _, item := range tuple {
			if err := checkOne(item); err != nil {
				return err
			}
		}
		for _, item := range tuple {
			if isGroupClass(item) {
				return ExceptionNewf(TypeError,
					"catching ExceptionGroup with except* is not allowed. Use except instead.")
			}
		}
		return nil
	}
	if err := checkOne(matchType); err != nil {
		return err
	}
	if isGroupClass(matchType) {
		return ExceptionNewf(TypeError,
			"catching ExceptionGroup with except* is not allowed. Use except instead.")
	}
	return nil
}

// ExceptionGroupMatch implements the VM's CHECK_EG_MATCH operation, the Go
// equivalent of CPython 3.15's _PyEval_ExceptionGroupMatch. It validates the
// handler type (checking ExceptionGroup is rejected, with CPython's exact
// unterminated sentence), matches an exception group or naked exception, and
// returns (match, rest) where either may be None. A naked exception that
// matches is wrapped in an ExceptionGroup("", (exc,)) with a tuple exceptions
// sequence, matching CPython's _PyEval_ExceptionGroupMatch; when the exception
// is a group, its split method is called through attribute lookup so a
// subclass override is honoured.
func ExceptionGroupMatch(excValue, matchType Object) (match, rest Object, err error) {
	if err := checkExceptStarTypeValid(matchType); err != nil {
		return nil, nil, err
	}
	if excValue == nil || excValue == None {
		return None, None, nil
	}
	if ExceptionGivenMatches(excValue, matchType) {
		if isExceptionGroup(excValue) {
			return excValue, None, nil
		}
		wrapped, err := exceptionGroupNew(BaseExceptionGroup,
			Tuple{String(""), Tuple{excValue}}, StringDict{})
		if err != nil {
			return nil, nil, err
		}
		// Deviation from CPython 3.15: CPython attaches a traceback built
		// from the current frame. gpython reuses the naked exception's
		// attached traceback (the VM sets it on handler entry) when present.
		if g, ok := wrapped.(*Exception); ok {
			if e, ok := excValue.(*Exception); ok && e.Traceback != nil {
				g.Traceback = e.Traceback
			}
		}
		return wrapped, None, nil
	}
	if isExceptionGroup(excValue) {
		splitAttr, err := GetAttrString(excValue, "split")
		if err != nil {
			return nil, nil, err
		}
		pair, err := Call(splitAttr, Tuple{matchType}, StringDict{})
		if err != nil {
			return nil, nil, err
		}
		tuple, ok := pair.(Tuple)
		if !ok {
			return nil, nil, ExceptionNewf(TypeError,
				"%s.split must return a tuple, not %s",
				excValue.Type().Name, pair.Type().Name)
		}
		if len(tuple) < 2 {
			return nil, nil, ExceptionNewf(TypeError,
				"%s.split must return a 2-tuple, got tuple of size %d",
				excValue.Type().Name, len(tuple))
		}
		return tuple[0], tuple[1], nil
	}
	return None, excValue, nil
}

// sameExceptionMetadata compares the metadata CPython's
// is_same_exception_metadata compares (traceback, context, cause; notes are
// not modelled), treating nil and None as the same absent value.
func sameExceptionMetadata(a, b *Exception) bool {
	sameObject := func(x, y Object) bool {
		xn := x == nil || x == None
		yn := y == nil || y == None
		if xn || yn {
			return xn && yn
		}
		tx := reflect.TypeOf(x)
		if tx != reflect.TypeOf(y) || !tx.Comparable() {
			return false
		}
		return x == y
	}
	return sameObject(a.Traceback, b.Traceback) &&
		sameObject(a.Context, b.Context) &&
		sameObject(a.Cause, b.Cause)
}

// collectLeafIDs adds the pointers of every leaf exception in exc to ids.
func collectLeafIDs(exc Object, ids map[*Exception]bool) {
	e, ok := exc.(*Exception)
	if !ok || e == nil {
		return
	}
	if !isExceptionGroup(e) {
		ids[e] = true
		return
	}
	children, err := exceptionGroupExceptions(e)
	if err != nil {
		return
	}
	for _, child := range children {
		collectLeafIDs(child, ids)
	}
}

// exceptionGroupProjection returns the sub-group of orig containing the leaf
// exceptions that appear in any group in keep, preserving orig's nesting and
// metadata, or None when no leaf is kept.
func exceptionGroupProjection(orig *Exception, keep []Object) (Object, error) {
	ids := make(map[*Exception]bool)
	for _, e := range keep {
		collectLeafIDs(e, ids)
	}
	if len(ids) == 0 {
		return None, nil
	}
	match, _, err := egSplitRecursive(orig, egMatcher{kind: egMatchByInstanceIDs, ids: ids}, false)
	if err != nil {
		return nil, err
	}
	if match == nil {
		return None, nil
	}
	return match, nil
}

// PrepReraiseStar implements the VM's PREP_RERAISE_STAR operation, the Go
// equivalent of CPython 3.15's _PyExc_PrepReraiseStar(orig, excs). excs is the
// Python list the except* handler loop builds: it holds exceptions raised or
// reraised by the handler bodies and the unhandled remainder (which may be
// None). Reraised exceptions have the same metadata as orig and are projected
// back into orig's structure; newly raised exceptions are collected in order
// with the projected reraised group appended last. Nil/none entries are
// skipped. With no exceptions to raise the result is None; with one newly
// raised exception and nothing else it is that exception itself, matching
// CPython.
func PrepReraiseStar(orig, excs Object) (Object, error) {
	origExc, ok := orig.(*Exception)
	if !ok {
		return nil, ExceptionNewf(TypeError, "orig must be an exception instance")
	}
	list, ok := excs.(*List)
	if !ok {
		return nil, ExceptionNewf(TypeError, "excs must be a list of exception instances")
	}
	if len(list.Items) == 0 {
		return None, nil
	}
	if !isExceptionGroup(origExc) {
		// Naked exception: at most one clause ran, with an optional trailing
		// None remainder (CPython asserts the same shape).
		first := list.Items[0]
		if first == nil || first == None {
			return None, nil
		}
		return first, nil
	}
	var raised []Object
	var reraised []Object
	for _, item := range list.Items {
		if item == nil || item == None {
			continue
		}
		e, ok := item.(*Exception)
		if !ok {
			return nil, ExceptionNewf(TypeError, "excs must contain exception instances")
		}
		if sameExceptionMetadata(e, origExc) {
			reraised = append(reraised, item)
		} else {
			raised = append(raised, item)
		}
	}
	reraisedEG, err := exceptionGroupProjection(origExc, reraised)
	if err != nil {
		return nil, err
	}
	if len(raised) == 0 {
		return reraisedEG, nil
	}
	raisedAll := raised
	if reraisedEG != None {
		raisedAll = append(raisedAll, reraisedEG)
	}
	if len(raisedAll) > 1 {
		return exceptionGroupNew(BaseExceptionGroup,
			Tuple{String(""), NewListFromItems(raisedAll)}, StringDict{})
	}
	return raisedAll[0], nil
}

// init installs the BaseExceptionGroup methods and read-only attributes. They
// are installed on BaseExceptionGroup so ExceptionGroup and Python subclasses
// inherit them through the MRO.
func init() {
	BaseExceptionGroup.Dict.Set("subgroup", MustNewMethod("subgroup", exceptionGroupSubgroupMethod, 0,
		"Return the subgroup of exceptions that match the condition."))
	BaseExceptionGroup.Dict.Set("split", MustNewMethod("split", exceptionGroupSplitMethod, 0,
		"Split the group into (match, rest) according to the condition."))
	BaseExceptionGroup.Dict.Set("derive", MustNewMethod("derive", exceptionGroupDeriveMethod, 0,
		"Return a new exception group with the same message and the given exceptions."))
	BaseExceptionGroup.Dict.Set("message", &Property{
		Fget: func(self Object) (Object, error) {
			return exceptionGroupMessage(self.(*Exception)), nil
		},
		Fset: func(self, value Object) error {
			return readonlyAttribute("message")
		},
		Fdel: func(self Object) error {
			return readonlyAttribute("message")
		},
	})
	BaseExceptionGroup.Dict.Set("exceptions", &Property{
		Fget: func(self Object) (Object, error) {
			return exceptionGroupExceptions(self.(*Exception))
		},
		Fset: func(self, value Object) error {
			return readonlyAttribute("exceptions")
		},
		Fdel: func(self Object) error {
			return readonlyAttribute("exceptions")
		},
	})
}
