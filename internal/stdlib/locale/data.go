// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Measured glibc langinfo and locale constants for _locale on Linux.

package locale

// localeConstants holds the platform constant values measured from CPython
// 3.15.3 on Linux/glibc x86_64. The values are the <locale.h> and <langinfo.h>
// macros CPython exposes on this platform; another libc uses its own numbers
// (FIXME phase 62: a non-Linux libc table is not carried).
var localeConstants = map[string]int{
	// <locale.h> categories.
	"LC_CTYPE":    0,
	"LC_NUMERIC":  1,
	"LC_TIME":     2,
	"LC_COLLATE":  3,
	"LC_MONETARY": 4,
	"LC_MESSAGES": 5,
	"LC_ALL":      6,
	"CHAR_MAX":    127,

	// <langinfo.h> items.
	"CODESET":     14,
	"RADIXCHAR":   65536,
	"THOUSEP":     65537,
	"YESEXPR":     327680,
	"NOEXPR":      327681,
	"CRNCYSTR":    262159,
	"ABDAY_1":     131072,
	"ABDAY_2":     131073,
	"ABDAY_3":     131074,
	"ABDAY_4":     131075,
	"ABDAY_5":     131076,
	"ABDAY_6":     131077,
	"ABDAY_7":     131078,
	"DAY_1":       131079,
	"DAY_2":       131080,
	"DAY_3":       131081,
	"DAY_4":       131082,
	"DAY_5":       131083,
	"DAY_6":       131084,
	"DAY_7":       131085,
	"ABMON_1":     131086,
	"ABMON_2":     131087,
	"ABMON_3":     131088,
	"ABMON_4":     131089,
	"ABMON_5":     131090,
	"ABMON_6":     131091,
	"ABMON_7":     131092,
	"ABMON_8":     131093,
	"ABMON_9":     131094,
	"ABMON_10":    131095,
	"ABMON_11":    131096,
	"ABMON_12":    131097,
	"MON_1":       131098,
	"MON_2":       131099,
	"MON_3":       131100,
	"MON_4":       131101,
	"MON_5":       131102,
	"MON_6":       131103,
	"MON_7":       131104,
	"MON_8":       131105,
	"MON_9":       131106,
	"MON_10":      131107,
	"MON_11":      131108,
	"MON_12":      131109,
	"AM_STR":      131110,
	"PM_STR":      131111,
	"D_T_FMT":     131112,
	"D_FMT":       131113,
	"T_FMT":       131114,
	"T_FMT_AMPM":  131115,
	"ERA":         131116,
	"ERA_D_FMT":   131118,
	"ALT_DIGITS":  131119,
	"ERA_D_T_FMT": 131120,
	"ERA_T_FMT":   131121,
	"_DATE_FMT":   131180,
}

// nlLanginfoC holds the C-locale nl_langinfo strings measured on CPython
// 3.15.3. CODESET is computed from the current LC_CTYPE instead of stored.
var nlLanginfoC = map[int]string{
	14:     "ANSI_X3.4-1968",
	65536:  ".",
	65537:  "",
	327680: "^[yY]",
	327681: "^[nN]",
	262159: "-",
}

// initLanginfo fills the fixed C-locale langinfo strings.
func initLanginfo() {
	abday := []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	day := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	abmon := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	mon := []string{
		"January", "February", "March", "April", "May", "June",
		"July", "August", "September", "October", "November", "December",
	}
	for i, s := range abday {
		nlLanginfoC[131072+i] = s
	}
	for i, s := range day {
		nlLanginfoC[131079+i] = s
	}
	for i, s := range abmon {
		nlLanginfoC[131086+i] = s
	}
	for i, s := range mon {
		nlLanginfoC[131098+i] = s
	}
	nlLanginfoC[131110] = "AM"
	nlLanginfoC[131111] = "PM"
	nlLanginfoC[131112] = "%a %b %e %H:%M:%S %Y"
	nlLanginfoC[131113] = "%m/%d/%y"
	nlLanginfoC[131114] = "%H:%M:%S"
	nlLanginfoC[131115] = "%I:%M:%S %p"
	nlLanginfoC[131116] = ""
	nlLanginfoC[131118] = ""
	nlLanginfoC[131119] = ""
	nlLanginfoC[131120] = ""
	nlLanginfoC[131121] = ""
	nlLanginfoC[131180] = "%a %b %e %H:%M:%S %Z %Y"
}
