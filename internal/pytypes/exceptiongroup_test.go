// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 24 internal/python/exceptiongroup.go: subgroup, split and derive,
// exception-group repr/str/args/message/exceptions, the read-only member
// errors, the matcher validation texts, ExceptionGroupMatch (the VM's
// CHECK_EG_MATCH helper), PrepReraiseStar (the PREP_RERAISE_STAR helper), and
// the smoke-test fixes to Tuple.repr and BaseException repr for one-element
// tuples/arguments.

package pytypes

import (
	"strings"
	"testing"
)

// egTestCall constructs a Python callable result with args.
func egTestCall(t *testing.T, fn Object, args ...Object) Object {
	t.Helper()
	res, err := Call(fn, Tuple(args), StringDict{})
	if err != nil {
		t.Fatalf("call failed: %v", err)
	}
	return res
}

// egTestExc constructs an exception of typ with args.
func egTestExc(t *testing.T, typ *Type, args ...Object) *Exception {
	t.Helper()
	return egTestCall(t, typ, args...).(*Exception)
}

// egTestGroup constructs an ExceptionGroup with msg and items.
func egTestGroup(t *testing.T, msg string, items ...Object) *Exception {
	t.Helper()
	obj := egTestCall(t, ExceptionGroup, String(msg), NewListFromItems(items))
	return obj.(*Exception)
}

// egTestRepr returns repr(obj).
func egTestRepr(t *testing.T, obj Object) string {
	t.Helper()
	s, err := ReprAsString(obj)
	if err != nil {
		t.Fatalf("repr failed: %v", err)
	}
	return s
}

// mustGetAttr returns GetAttrString(self, name), failing the test on error.
func mustGetAttr(t *testing.T, self Object, name string) Object {
	t.Helper()
	attr, err := GetAttrString(self, name)
	if err != nil {
		t.Fatalf("GetAttrString(%T, %q) failed: %v", self, name, err)
	}
	return attr
}

// egErrText returns the str() text of a Python exception error, falling back
// to the Go error string for non-Exception errors. Go's Exception.Error()
// quotes the first argument as a repr, while Python str() does not.
func egErrText(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return ""
	}
	if e, ok := err.(*Exception); ok {
		s, serr := StrAsString(e)
		if serr == nil {
			return s
		}
	}
	return err.Error()
}

// egTestSubtype builds a ready BaseExceptionGroup subclass for testing
// overridden split/derive behaviour. Go's NewType copies TPFLAGS_READY from
// an already-ready base, so the test constructs the type directly and calls
// Ready.
func egTestSubtype(t *testing.T, name string, base *Type, methods map[string]Object) *Type {
	t.Helper()
	typ := &Type{
		ObjectType: TypeType,
		Name:       name,
		Doc:        name,
		Init:       ObjectInit,
		New:        exceptionGroupNew,
		Dict:       NewStringDict(),
		Bases:      Tuple{base},
		Base:       base,
	}
	for k, v := range methods {
		typ.Dict.Set(k, v)
	}
	if err := typ.Ready(); err != nil {
		t.Fatalf("%s Ready failed: %v", name, err)
	}
	return typ
}

// TestExceptionGroupReprAndAttributes checks str, repr, message, exceptions and
// args against CPython 3.15's values, including the list-vs-tuple repr rule
// and a nested group.
func TestExceptionGroupReprAndAttributes(t *testing.T) {
	v := egTestExc(t, ValueError, Int(1))
	inner := egTestGroup(t, "inner", egTestExc(t, TypeError, Int(2)))
	g := egTestGroup(t, "m", v, inner)
	if got, want := egTestRepr(t, g), "ExceptionGroup('m', [ValueError(1), ExceptionGroup('inner', [TypeError(2)])])"; got != want {
		t.Errorf("repr = %q, want %q", got, want)
	}
	str, err := StrAsString(g)
	if err != nil || str != "m (2 sub-exceptions)" {
		t.Errorf("str = %q (err %v), want %q", str, err, "m (2 sub-exceptions)")
	}
	one := egTestGroup(t, "m", v)
	if str, _ := StrAsString(one); str != "m (1 sub-exception)" {
		t.Errorf("one-item str = %q", str)
	}
	if got, want := egTestRepr(t, one), "ExceptionGroup('m', [ValueError(1)])"; got != want {
		t.Errorf("one-item repr = %q, want %q", got, want)
	}
	msg, _ := GetAttrString(g, "message")
	if msg != String("m") {
		t.Errorf("message = %#v, want 'm'", msg)
	}
	excs, _ := GetAttrString(g, "exceptions")
	if tuple, ok := excs.(Tuple); !ok || len(tuple) != 2 || tuple[0] != v {
		t.Errorf("exceptions = %#v", excs)
	}
	args, _ := GetAttrString(g, "args")
	if tuple, ok := args.(Tuple); !ok || len(tuple) != 2 || tuple[0] != String("m") {
		t.Errorf("args = %#v", args)
	}
	// A tuple second argument reprs as a tuple (using the fixed one-element
	// tuple repr).
	gt := egTestCall(t, ExceptionGroup, String("m"), Tuple{v})
	if got, want := egTestRepr(t, gt), "ExceptionGroup('m', (ValueError(1),))"; got != want {
		t.Errorf("tuple-arg repr = %q, want %q", got, want)
	}
	// Message quoting matches CPython.
	q := egTestGroup(t, "a'b\n", v)
	if got, want := egTestRepr(t, q), `ExceptionGroup("a'b\n", [ValueError(1)])`; got != want {
		t.Errorf("quoted repr = %q, want %q", got, want)
	}
}

// TestExceptionGroupReadonlyMembers checks that message and exceptions reject
// assignment and deletion with CPython 3.15's "readonly attribute" text.
func TestExceptionGroupReadonlyMembers(t *testing.T) {
	g := egTestGroup(t, "m", egTestExc(t, ValueError, Int(1)))
	for _, name := range []string{"message", "exceptions"} {
		if _, err := SetAttrString(g, name, String("x")); err == nil {
			t.Errorf("set %s succeeded", name)
		} else if !strings.Contains(err.Error(), "readonly attribute") {
			t.Errorf("set %s error = %v", name, err)
		}
		if err := DeleteAttrString(g, name); err == nil {
			t.Errorf("delete %s succeeded", name)
		} else if !strings.Contains(err.Error(), "readonly attribute") {
			t.Errorf("delete %s error = %v", name, err)
		}
	}
}

// TestExceptionGroupMethods checks subgroup/split/derive through Python bound
// method lookup, including nested matching, predicate matching, BaseException
// downcast and the method argument errors.
func TestExceptionGroupMethods(t *testing.T) {
	v1 := egTestExc(t, ValueError, Int(1))
	t2 := egTestExc(t, TypeError, Int(2))
	innerV := egTestExc(t, ValueError, Int(3))
	k4 := egTestExc(t, KeyError, Int(4))
	inner := egTestGroup(t, "inner", innerV, k4)
	g := egTestGroup(t, "m", v1, t2, inner)

	subgroup, err := GetAttrString(g, "subgroup")
	if err != nil {
		t.Fatalf("no subgroup attribute: %v", err)
	}
	got := egTestCall(t, subgroup, ValueError)
	if gotRepr := egTestRepr(t, got); gotRepr != "ExceptionGroup('m', [ValueError(1), ExceptionGroup('inner', [ValueError(3)])])" {
		t.Errorf("subgroup(ValueError) = %s", gotRepr)
	}
	if got := egTestCall(t, subgroup, TypeError); egTestRepr(t, got) != "ExceptionGroup('m', [TypeError(2)])" {
		t.Errorf("subgroup(TypeError) = %s", egTestRepr(t, got))
	}
	if got := egTestCall(t, subgroup, KeyError); egTestRepr(t, got) != "ExceptionGroup('m', [ExceptionGroup('inner', [KeyError(4)])])" {
		t.Errorf("subgroup(KeyError) = %s", egTestRepr(t, got))
	}
	if got := egTestCall(t, subgroup, ZeroDivisionError); got != None {
		t.Errorf("subgroup(ZeroDivisionError) = %#v, want None", got)
	}
	if got := egTestCall(t, subgroup, Tuple{ValueError, KeyError}); egTestRepr(t, got) != "ExceptionGroup('m', [ValueError(1), ExceptionGroup('inner', [ValueError(3), KeyError(4)])])" {
		t.Errorf("subgroup(tuple) = %s", egTestRepr(t, got))
	}
	// A callable (not a class) is a predicate.
	pred := egTestCall(t, subgroup, MustNewMethod("pred", func(self Object, args Tuple) (Object, error) {
		e := args[0].(*Exception)
		return NewBool(e.Type() == ValueError), nil
	}, 0, "pred"))
	if gotRepr := egTestRepr(t, pred); gotRepr != "ExceptionGroup('m', [ValueError(1), ExceptionGroup('inner', [ValueError(3)])])" {
		t.Errorf("subgroup(pred) = %s", gotRepr)
	}
	// A predicate returning a non-true value is false; an exception from the
	// predicate propagates.
	falsePred := egTestCall(t, subgroup, MustNewMethod("falsePred", func(self Object, args Tuple) (Object, error) {
		return NewListFromItems(nil), nil
	}, 0, "falsePred"))
	if falsePred != None {
		t.Errorf("subgroup(falsePred) = %#v, want None", falsePred)
	}
	boomPred := MustNewMethod("boomPred", func(self Object, args Tuple) (Object, error) {
		return nil, ExceptionNewf(RuntimeError, "boom")
	}, 0, "boomPred")
	if _, err := Call(subgroup, Tuple{boomPred}, StringDict{}); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("subgroup(boomPred) error = %v", err)
	}
	// An invalid condition matches CPython's message.
	badCond := egTestExc(t, ValueError, Int(1))
	if _, err := Call(subgroup, Tuple{badCond}, StringDict{}); err == nil ||
		egErrText(t, err) != "expected an exception type, a tuple of exception types, or a callable (other than a class)" {
		t.Errorf("subgroup(bad condition) error = %v", err)
	}
	if _, err := Call(subgroup, Tuple{IntType}, StringDict{}); err == nil ||
		!strings.Contains(err.Error(), "expected an exception type") {
		t.Errorf("subgroup(non-exception class) error = %v", err)
	}
	if _, err := Call(subgroup, Tuple{Tuple{ValueError, Int(1)}}, StringDict{}); err == nil ||
		!strings.Contains(err.Error(), "expected an exception type") {
		t.Errorf("subgroup(bad tuple) error = %v", err)
	}
	// Empty tuple matches nothing.
	if got := egTestCall(t, subgroup, Tuple{}); got != None {
		t.Errorf("subgroup(()) = %#v, want None", got)
	}

	split, err := GetAttrString(g, "split")
	if err != nil {
		t.Fatalf("no split attribute: %v", err)
	}
	pair := egTestCall(t, split, ValueError).(Tuple)
	if len(pair) != 2 {
		t.Fatalf("split = %#v, want 2-tuple", pair)
	}
	if egTestRepr(t, pair[0]) != egTestRepr(t, egTestCall(t, subgroup, ValueError)) {
		t.Errorf("split match = %s", egTestRepr(t, pair[0]))
	}
	if egTestRepr(t, pair[1]) != "ExceptionGroup('m', [TypeError(2), ExceptionGroup('inner', [KeyError(4)])])" {
		t.Errorf("split rest = %s", egTestRepr(t, pair[1]))
	}
	pair = egTestCall(t, split, ZeroDivisionError).(Tuple)
	if pair[0] != None {
		t.Errorf("split no-match part = %#v, want None", pair[0])
	}
	if egTestRepr(t, pair[1]) != egTestRepr(t, g) {
		t.Errorf("split no-match rest = %s, want whole group", egTestRepr(t, pair[1]))
	}

	// derive returns a plain ExceptionGroup (even on a subclass), validates
	// its argument like the constructor, and preserves message.
	derive, _ := GetAttrString(g, "derive")
	derived := egTestCall(t, derive, NewListFromItems([]Object{v1}))
	if egTestRepr(t, derived) != "ExceptionGroup('m', [ValueError(1)])" {
		t.Errorf("derive = %s", egTestRepr(t, derived))
	}
	for _, tc := range []struct {
		arg  Object
		want string
	}{
		{NewListFromItems(nil), "second argument (exceptions) must be a non-empty sequence"},
		{NewListFromItems([]Object{Int(1)}), "Item 0 of second argument (exceptions) is not an exception"},
		{Int(1), "second argument (exceptions) must be a sequence"},
	} {
		if _, err := Call(derive, Tuple{tc.arg}, StringDict{}); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("derive(%#v) error = %v, want %q", tc.arg, err, tc.want)
		}
	}
	// Bound method argument errors.
	if _, err := Call(subgroup, Tuple{}, StringDict{}); err == nil ||
		egErrText(t, err) != "BaseExceptionGroup.subgroup() takes exactly one argument (0 given)" {
		t.Errorf("subgroup() error = %v", err)
	}
	kw := NewStringDictFromItems(DictItem{Key: "matcher_value", Value: ValueError})
	if _, err := Call(subgroup, Tuple{}, kw); err == nil ||
		!strings.Contains(err.Error(), "takes no keyword arguments") {
		t.Errorf("subgroup(kw=) error = %v", err)
	}
}

// TestExceptionGroupBaseDowncastAndSubtype checks BaseExceptionGroup's
// downcast and the fact that derive/split/subgroup use the public
// constructor (so a subclass derives a plain ExceptionGroup).
func TestExceptionGroupBaseDowncastAndSubtype(t *testing.T) {
	ki := egTestExc(t, KeyboardInterrupt)
	v := egTestExc(t, ValueError, Int(1))
	bg := egTestCall(t, BaseExceptionGroup, String("b"), NewListFromItems([]Object{ki, v})).(*Exception)
	if bg.Type() != BaseExceptionGroup {
		t.Errorf("mixed BaseExceptionGroup type = %v", bg.Type())
	}
	if got := egTestCall(t, mustGetAttr(t, bg, "subgroup"), KeyboardInterrupt); egTestRepr(t, got) != "BaseExceptionGroup('b', [KeyboardInterrupt()])" {
		t.Errorf("subgroup(KeyboardInterrupt) = %s", egTestRepr(t, got))
	}
	if got := egTestCall(t, mustGetAttr(t, bg, "subgroup"), ValueError); egTestRepr(t, got) != "ExceptionGroup('b', [ValueError(1)])" {
		t.Errorf("subgroup(ValueError) = %s", egTestRepr(t, got))
	}
	// BaseExceptionGroup with only Exceptions downcasts.
	down := egTestCall(t, BaseExceptionGroup, String("b"), NewListFromItems([]Object{v})).(*Exception)
	if down.Type() != ExceptionGroup {
		t.Errorf("all-Exception BaseExceptionGroup type = %v, want ExceptionGroup", down.Type())
	}
	// A subclass's derive returns a plain ExceptionGroup.
	sub := egTestSubtype(t, "MyEG", ExceptionGroup, nil)
	sgObj, err := exceptionGroupNew(sub, Tuple{String("mm"), NewListFromItems([]Object{v})}, StringDict{})
	if err != nil {
		t.Fatalf("subclass construction failed: %v", err)
	}
	sg := sgObj.(*Exception)
	if sg.Type() != sub {
		t.Errorf("subclass instance type = %v, want MyEG", sg.Type())
	}
	derived := egTestCall(t, mustGetAttr(t, sg, "derive"), NewListFromItems([]Object{v}))
	if derived.Type() != ExceptionGroup {
		t.Errorf("subclass derive type = %v, want ExceptionGroup", derived.Type())
	}
}

// TestExceptionGroupMatchHelper checks the VM matching helper: full/partial
// matches, naked wrapping with a tuple exceptions sequence, None input, the
// invalid-type errors, and the split override error paths.
func TestExceptionGroupMatchHelper(t *testing.T) {
	v := egTestExc(t, ValueError, Int(1))
	t2 := egTestExc(t, TypeError, Int(2))
	orig := egTestGroup(t, "m", v, t2)

	match, rest, err := ExceptionGroupMatch(orig, ExceptionType)
	if err != nil {
		t.Fatalf("ExceptionGroupMatch full failed: %v", err)
	}
	if match != orig || rest != None {
		t.Errorf("full match = (%#v, %#v), want (orig, None)", match, rest)
	}
	match, rest, err = ExceptionGroupMatch(orig, ValueError)
	if err != nil {
		t.Fatalf("ExceptionGroupMatch partial failed: %v", err)
	}
	if egTestRepr(t, match) != "ExceptionGroup('m', [ValueError(1)])" ||
		egTestRepr(t, rest) != "ExceptionGroup('m', [TypeError(2)])" {
		t.Errorf("partial match = (%s, %s)", egTestRepr(t, match), egTestRepr(t, rest))
	}
	match, rest, err = ExceptionGroupMatch(orig, KeyError)
	if err != nil {
		t.Fatalf("ExceptionGroupMatch no-match failed: %v", err)
	}
	if match != None || egTestRepr(t, rest) != egTestRepr(t, orig) {
		t.Errorf("no match = (%#v, %s), want (None, copy of orig)", match, egTestRepr(t, rest))
	}
	// None as current exception returns (None, None).
	if match, rest, err := ExceptionGroupMatch(None, ValueError); err != nil || match != None || rest != None {
		t.Errorf("None match = (%#v, %#v, %v), want (None, None, nil)", match, rest, err)
	}
	// Naked exception match wraps with a tuple exceptions sequence and copies
	// the traceback when present.
	naked := egTestExc(t, ValueError, Int(5))
	naked.Traceback = &Traceback{Frame: &Frame{Code: &Code{Name: "f"}}}
	match, rest, err = ExceptionGroupMatch(naked, ValueError)
	if err != nil {
		t.Fatalf("ExceptionGroupMatch naked failed: %v", err)
	}
	if rest != None {
		t.Errorf("naked rest = %#v, want None", rest)
	}
	if got := egTestRepr(t, match); got != "ExceptionGroup('', (ValueError(5),))" {
		t.Errorf("naked match repr = %q", got)
	}
	if g := match.(*Exception); g.Traceback != naked.Traceback {
		t.Errorf("naked wrapped traceback = %#v, want naked's traceback", g.Traceback)
	}
	// Invalid types.
	for _, bad := range []Object{Int(1), ExceptionGroup, Tuple{ValueError, ExceptionGroup}, Tuple{Int(1)}, IntType} {
		_, _, err := ExceptionGroupMatch(orig, bad)
		if err == nil {
			t.Errorf("ExceptionGroupMatch(type=%#v) succeeded", bad)
		}
	}
	if _, _, err := ExceptionGroupMatch(orig, Int(1)); err == nil ||
		!strings.Contains(err.Error(), "catching classes that do not inherit from BaseException is not allowed") {
		t.Errorf("invalid type error = %v", err)
	}
	if _, _, err := ExceptionGroupMatch(orig, ExceptionGroup); err == nil ||
		egErrText(t, err) != "catching ExceptionGroup with except* is not allowed. Use except instead." {
		t.Errorf("ExceptionGroup type error = %v", err)
	}

	// A subclass whose split returns a non-tuple / short tuple gets CPython's
	// TypeError texts.
	badSplit := egTestSubtype(t, "BadSplit", BaseExceptionGroup, map[string]Object{
		"split": MustNewMethod("split", func(self Object, args Tuple) (Object, error) {
			return Int(1), nil
		}, 0, "split"),
	})
	bgObj, err := exceptionGroupNew(badSplit, Tuple{String("m"), NewListFromItems([]Object{v})}, StringDict{})
	if err != nil {
		t.Fatalf("BadSplit construction failed: %v", err)
	}
	if _, _, err := ExceptionGroupMatch(bgObj, ValueError); err == nil ||
		egErrText(t, err) != "BadSplit.split must return a tuple, not int" {
		t.Errorf("bad split type error = %v", err)
	}
	shortSplit := egTestSubtype(t, "ShortSplit", BaseExceptionGroup, map[string]Object{
		"split": MustNewMethod("split", func(self Object, args Tuple) (Object, error) {
			return Tuple{None}, nil
		}, 0, "split"),
	})
	ssObj, err := exceptionGroupNew(shortSplit, Tuple{String("m"), NewListFromItems([]Object{v})}, StringDict{})
	if err != nil {
		t.Fatalf("ShortSplit construction failed: %v", err)
	}
	if _, _, err := ExceptionGroupMatch(ssObj, ValueError); err == nil ||
		egErrText(t, err) != "ShortSplit.split must return a 2-tuple, got tuple of size 1" {
		t.Errorf("short split error = %v", err)
	}

	// derive returning a non-group is rejected by subset.
	badDerive := egTestSubtype(t, "BadDerive", BaseExceptionGroup, map[string]Object{
		"derive": MustNewMethod("derive", func(self Object, args Tuple) (Object, error) {
			return Int(1), nil
		}, 0, "derive"),
	})
	bdObj, err := exceptionGroupNew(badDerive, Tuple{String("m"), NewListFromItems([]Object{v})}, StringDict{})
	if err != nil {
		t.Fatalf("BadDerive construction failed: %v", err)
	}
	if _, err := exceptionGroupSubgroup(bdObj.(*Exception), ValueError); err == nil ||
		egErrText(t, err) != "derive must return an instance of BaseExceptionGroup" {
		t.Errorf("bad derive error = %v", err)
	}
}

// TestPrepReraiseStarHelper checks the VM reraising helper against the
// structure-preserving projection rules measured from CPython 3.15:
// None when nothing is left, a single raised exception itself, reraised groups
// projected into the original structure with its metadata, and new exceptions
// collected before the projected remainder in a new "" group.
func TestPrepReraiseStarHelper(t *testing.T) {
	origTB := &Traceback{Frame: &Frame{Code: &Code{Name: "orig"}}}
	v := egTestExc(t, ValueError, Int(1))
	t2 := egTestExc(t, TypeError, Int(2))
	k3 := egTestExc(t, KeyError, Int(3))
	orig := egTestGroup(t, "m", v, t2, k3)
	orig.Traceback = origTB
	match, rest, err := ExceptionGroupMatch(orig, ValueError)
	if err != nil {
		t.Fatalf("ExceptionGroupMatch failed: %v", err)
	}
	if m := match.(*Exception); m.Traceback != origTB {
		t.Errorf("match traceback = %#v, want orig's", m.Traceback)
	}

	if got, err := PrepReraiseStar(orig, NewListFromItems(nil)); err != nil || got != None {
		t.Errorf("empty = (%#v, %v), want None", got, err)
	}
	if got, err := PrepReraiseStar(orig, NewListFromItems([]Object{None})); err != nil || got != None {
		t.Errorf("only None = (%#v, %v), want None", got, err)
	}
	// Reraised match alone projects just ValueError out of orig, keeping the
	// original structure and metadata.
	got, err := PrepReraiseStar(orig, NewListFromItems([]Object{match}))
	if err != nil {
		t.Fatalf("reraised match failed: %v", err)
	}
	if egTestRepr(t, got) != "ExceptionGroup('m', [ValueError(1)])" {
		t.Errorf("reraised match = %s", egTestRepr(t, got))
	}
	if g := got.(*Exception); g.Traceback != origTB {
		t.Errorf("projected traceback = %#v, want orig's", g.Traceback)
	}
	// Reraised rest plus remainder both project back into the original.
	got, err = PrepReraiseStar(orig, NewListFromItems([]Object{match, rest}))
	if err != nil {
		t.Fatalf("reraised both failed: %v", err)
	}
	if egTestRepr(t, got) != "ExceptionGroup('m', [ValueError(1), TypeError(2), KeyError(3)])" {
		t.Errorf("reraised both = %s", egTestRepr(t, got))
	}
	// A newly raised exception (different traceback metadata) alone is itself.
	raised := egTestExc(t, IndexError, String("i"))
	raised.Traceback = &Traceback{Frame: &Frame{Code: &Code{Name: "handler"}}}
	got, err = PrepReraiseStar(orig, NewListFromItems([]Object{raised}))
	if err != nil {
		t.Fatalf("single raised failed: %v", err)
	}
	if got != raised {
		t.Errorf("single raised = %#v, want raised itself", got)
	}
	// Raised first, projected remainder appended last, message "".
	got, err = PrepReraiseStar(orig, NewListFromItems([]Object{raised, match, rest}))
	if err != nil {
		t.Fatalf("raised plus remainder failed: %v", err)
	}
	if egTestRepr(t, got) != "ExceptionGroup('', [IndexError('i'), ExceptionGroup('m', [ValueError(1), TypeError(2), KeyError(3)])])" {
		t.Errorf("raised plus remainder = %s", egTestRepr(t, got))
	}
	// Two new exceptions are siblings in a "" group.
	raised2 := egTestExc(t, RuntimeError, String("r"))
	raised2.Traceback = &Traceback{Frame: &Frame{Code: &Code{Name: "handler2"}}}
	got, err = PrepReraiseStar(orig, NewListFromItems([]Object{raised, raised2}))
	if err != nil {
		t.Fatalf("two raised failed: %v", err)
	}
	if egTestRepr(t, got) != "ExceptionGroup('', [IndexError('i'), RuntimeError('r')])" {
		t.Errorf("two raised = %s", egTestRepr(t, got))
	}
	// Naked original returns its single entry, skipping a trailing None.
	naked := egTestExc(t, ValueError, Int(5))
	if got, err := PrepReraiseStar(naked, NewListFromItems([]Object{raised, None})); err != nil || got != raised {
		t.Errorf("naked raised = (%#v, %v), want raised", got, err)
	}
	if got, err := PrepReraiseStar(naked, NewListFromItems([]Object{None})); err != nil || got != None {
		t.Errorf("naked None = (%#v, %v), want None", got, err)
	}
	// Bad arguments.
	if _, err := PrepReraiseStar(Int(1), NewListFromItems(nil)); err == nil {
		t.Error("PrepReraiseStar(bad orig) succeeded")
	}
	if _, err := PrepReraiseStar(orig, Int(1)); err == nil {
		t.Error("PrepReraiseStar(bad excs) succeeded")
	}
	if _, err := PrepReraiseStar(orig, NewListFromItems([]Object{Int(1)})); err == nil {
		t.Error("PrepReraiseStar(non-exception item) succeeded")
	}
}

// TestTupleReprOneElement smoke regression: the phase 24 naked-match repr
// exposed that a one-element tuple repr missed the trailing comma.
func TestTupleReprOneElement(t *testing.T) {
	for _, tc := range []struct {
		t    Tuple
		want string
	}{
		{Tuple{}, "()"},
		{Tuple{Int(1)}, "(1,)"},
		{Tuple{Int(1), Int(2)}, "(1, 2)"},
		{Tuple{String("x")}, "('x',)"},
	} {
		if got, want := egTestRepr(t, tc.t), tc.want; got != want {
			t.Errorf("repr(%#v) = %q, want %q", tc.t, got, want)
		}
	}
	// Lists are unaffected by the tuple comma rule.
	if got := egTestRepr(t, NewListFromItems([]Object{Int(1)})); got != "[1]" {
		t.Errorf("repr(list) = %q, want [1]", got)
	}
}

// TestExceptionReprOneArg smoke regression: fixing Tuple.repr exposed that
// BaseException repr relied on the missing comma for a single argument.
func TestExceptionReprOneArg(t *testing.T) {
	for _, tc := range []struct {
		exc  *Exception
		want string
	}{
		{egTestExc(t, ValueError), "ValueError()"},
		{egTestExc(t, ValueError, Int(1)), "ValueError(1)"},
		{egTestExc(t, ValueError, String("x")), "ValueError('x')"},
		{egTestExc(t, ValueError, Int(1), Int(2)), "ValueError(1, 2)"},
	} {
		if got, want := egTestRepr(t, tc.exc), tc.want; got != want {
			t.Errorf("repr = %q, want %q", got, want)
		}
	}
}

// boolErrorObject is a value object whose __bool__ raises, used to test the
// predicate truth-value error path.
type boolErrorObject struct{}

// Type reports the object as a plain Python object.
func (boolErrorObject) Type() *Type { return ObjectType }

// M__call__ makes the object a callable predicate returning itself.
func (boolErrorObject) M__call__(args Tuple, kwargs StringDict) (Object, error) {
	return boolErrorObject{}, nil
}

// M__bool__ fails with a RuntimeError.
func (boolErrorObject) M__bool__() (Object, error) {
	return nil, ExceptionNewf(RuntimeError, "bool boom")
}

// TestExceptionGroupInternalErrorPaths covers the defensive branches of the
// helpers that ordinary construction cannot reach: a missing/non-tuple
// exceptions attribute, a missing message, a manual repr whose args are not
// the constructor pair, a predicate whose truth value raises, and an unknown
// matcher kind.
func TestExceptionGroupInternalErrorPaths(t *testing.T) {
	// Message fallback and exceptions attribute errors.
	manual := &Exception{Base: ExceptionGroup, Args: Tuple{String("m")}, Dict: NewStringDict()}
	if got := exceptionGroupMessage(manual); got != "" {
		t.Errorf("missing message = %q, want empty", got)
	}
	if _, err := exceptionGroupExceptions(manual); err == nil {
		t.Error("missing exceptions attribute did not error")
	}
	manual.Dict.Set("message", String("m"))
	manual.Dict.Set("exceptions", Int(1))
	if _, err := exceptionGroupExceptions(manual); err == nil {
		t.Error("non-tuple exceptions attribute did not error")
	}
	// Repr fallback when args is not the two-argument pair uses the tuple
	// exceptions repr.
	manual.Dict.Set("exceptions", Tuple{egTestExc(t, ValueError, Int(1))})
	got, err := exceptionGroupRepr(manual)
	if err != nil {
		t.Fatalf("manual repr failed: %v", err)
	}
	if got != String("ExceptionGroup('m', (ValueError(1),))") {
		t.Errorf("manual repr = %#v", got)
	}
	// A predicate whose truth value raises propagates the error.
	matcher, err := getMatcherType(boolErrorObject{})
	if err != nil {
		t.Fatalf("getMatcherType(boolErrorObject) failed: %v", err)
	}
	if _, err := egSplitMatches(Int(1), matcher); err == nil || !strings.Contains(err.Error(), "bool boom") {
		t.Errorf("predicate truth error = %v", err)
	}
	// An unknown matcher kind matches nothing.
	if m, err := egSplitMatches(Int(1), egMatcher{kind: egMatcherKind(99)}); err != nil || m {
		t.Errorf("unknown matcher = (%v, %v), want (false, nil)", m, err)
	}
	// Partial split with constructRest=false leaves rest nil.
	g := egTestGroup(t, "m", egTestExc(t, ValueError, Int(1)), egTestExc(t, TypeError, Int(2)))
	m, r, err := egSplitRecursive(g, egMatcher{kind: egMatchByType, value: ValueError}, false)
	if err != nil || m == nil || r != nil {
		t.Errorf("splitRecursive no-rest = (%#v, %#v, %v), want match and nil rest", m, r, err)
	}
}
