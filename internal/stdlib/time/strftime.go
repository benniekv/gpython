// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// time.strftime for the C locale.

package time

import (
	"fmt"
	"strings"
	stdtime "time"

	"github.com/go-python/gpython/internal/pytypes"
)

// weekdayAbbr and monthAbbr are the C-locale names glibc's strftime uses.
var weekdayAbbr = [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
var weekdayFull = [7]string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
var monthAbbr = [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
var monthFull = [12]string{
	"January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December",
}

// timeStrftime implements time.strftime(format[, tuple]).
func timeStrftime(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "strftime() takes no keyword arguments")
	}
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"strftime() takes from 1 to 2 positional arguments but %d were given", len(args))
	}
	formatObj, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"strftime() argument 1 must be str, not %s", args[0].Type().Name)
	}
	var p *parsedTuple
	var err error
	if len(args) == 2 {
		p, err = parseTimeTuple(args[1], "strftime")
		if err != nil {
			return nil, err
		}
	} else {
		st, err := localStructTime(wallSeconds())
		if err != nil {
			return nil, err
		}
		p = &parsedTuple{hasSTM: true, zone: st.zone, gmtoff: st.gmtoff}
		for i := 0; i < 9; i++ {
			p.fields[i] = int(st.items[i].(pytypes.Int))
		}
	}
	text, err := formatStrftime(string(formatObj), p)
	if err != nil {
		return nil, err
	}
	return pytypes.String(text), nil
}

// padNumeric formats value with pad flags and width following glibc strftime.
func padNumeric(value int, flags byte, width int, defaultPad byte) string {
	negative := value < 0
	digits := fmt.Sprintf("%d", value)
	if negative {
		digits = digits[1:]
	}
	pad := defaultPad
	switch flags {
	case '-':
		pad = 0
	case '_':
		pad = ' '
	case '0':
		pad = '0'
	}
	sign := ""
	if negative {
		sign = "-"
	}
	if pad == 0 {
		return sign + digits
	}
	if width < len(digits)+len(sign) {
		width = len(digits) + len(sign)
	}
	if pad == '0' {
		return sign + strings.Repeat("0", width-len(digits)-len(sign)) + digits
	}
	return strings.Repeat(string(pad), width-len(digits)-len(sign)) + sign + digits
}

// twoDigit formats a zero-padded two-digit number.
func twoDigit(value int, flags byte, width int) string {
	if width == 0 {
		width = 2
	}
	if flags == 0 {
		flags = '0'
	}
	return padNumeric(value, flags, width, '0')
}

// formatTimeField renders one non-composite strftime directive. ok reports
// whether the directive is supported.
func formatTimeField(directive byte, flags byte, width int, p *parsedTuple) (string, bool, error) {
	f := p.fields
	y, mo, md := f[0], f[1], f[2]
	hh, mm, ss := f[3], f[4], f[5]
	wd := ((f[6] % 7) + 7) % 7
	yday := f[7]
	date := stdtime.Date(y, stdtime.Month(mo), md, hh, mm, ss, 0, stdtime.UTC)
	var text string
	switch directive {
	case 'a':
		text = weekdayAbbr[wd]
	case 'A':
		text = weekdayFull[wd]
	case 'b', 'h':
		text = monthAbbr[((mo-1)%12+12)%12]
	case 'B':
		text = monthFull[((mo-1)%12+12)%12]
	case 'C':
		text = twoDigit(y/100, flags, width)
	case 'd':
		text = twoDigit(md, flags, width)
	case 'e':
		if flags == 0 {
			flags = '_'
		}
		text = twoDigit(md, flags, width)
	case 'H':
		text = twoDigit(hh, flags, width)
	case 'I':
		hr := hh % 12
		if hr == 0 {
			hr = 12
		}
		text = twoDigit(hr, flags, width)
	case 'j':
		if width == 0 {
			width = 3
		}
		text = twoDigit(yday, flags, width)
	case 'k':
		if flags == 0 {
			flags = '_'
		}
		text = twoDigit(hh, flags, width)
	case 'l':
		if flags == 0 {
			flags = '_'
		}
		hr := hh % 12
		if hr == 0 {
			hr = 12
		}
		text = twoDigit(hr, flags, width)
	case 'm':
		text = twoDigit(mo, flags, width)
	case 'M':
		text = twoDigit(mm, flags, width)
	case 'p':
		if hh < 12 {
			text = "AM"
		} else {
			text = "PM"
		}
	case 'P':
		if hh < 12 {
			text = "am"
		} else {
			text = "pm"
		}
	case 'S':
		text = twoDigit(ss, flags, width)
	case 'u':
		text = fmt.Sprintf("%d", wd+1)
	case 'U':
		sunIdx := (wd + 1) % 7
		week := (yday - 1 + 7 - sunIdx) / 7
		text = twoDigit(week, flags, width)
	case 'V':
		_, week := date.ISOWeek()
		text = twoDigit(week, flags, width)
	case 'w':
		text = fmt.Sprintf("%d", (wd+1)%7)
	case 'W':
		week := (yday - 1 + 7 - wd) / 7
		text = twoDigit(week, flags, width)
	case 'y':
		yr := y % 100
		if yr < 0 {
			yr = -yr
		}
		text = twoDigit(yr, flags, width)
	case 'Y':
		if flags == 0 && width == 0 {
			text = fmt.Sprintf("%d", y)
		} else {
			text = padNumeric(y, flags, width, '0')
		}
	case 'g':
		isoYear, _ := date.ISOWeek()
		text = twoDigit(isoYear%100, flags, width)
	case 'G':
		isoYear, _ := date.ISOWeek()
		text = fmt.Sprintf("%d", isoYear)
	case 'Z':
		text = zoneNameForStrftime(p)
	case 'z':
		text = formatGmtoffForStrftime(p)
	case 's':
		loc := localZone()
		t := stdtime.Date(y, stdtime.Month(mo), md, hh, mm, ss, 0, loc)
		text = fmt.Sprintf("%d", t.Unix())
	case 'n':
		text = "\n"
	case 't':
		text = "\t"
	case '%':
		text = "%"
	default:
		return "", false, nil
	}
	if flags == '^' {
		text = strings.ToUpper(text)
	}
	return text, true, nil
}

// zoneNameForStrftime returns the %Z text: the struct_time tm_zone when it has
// one, otherwise the current local zone name.
func zoneNameForStrftime(p *parsedTuple) string {
	if p.hasSTM {
		if s, ok := p.zone.(pytypes.String); ok {
			return string(s)
		}
	}
	if daylightFlag != 0 && p.fields[8] > 0 {
		return tzNames[1]
	}
	return tzNames[0]
}

// formatGmtoffForStrftime returns the %z text from the struct_time tm_gmtoff,
// which is zero for a plain tuple.
func formatGmtoffForStrftime(p *parsedTuple) string {
	off := 0
	if p.hasSTM {
		if n, ok := p.gmtoff.(pytypes.Int); ok {
			off = int(n)
		}
	}
	sign := '+'
	if off < 0 {
		sign = '-'
		off = -off
	}
	return fmt.Sprintf("%c%02d%02d", sign, off/3600, (off%3600)/60)
}

// formatStrftime expands format against the parsed time tuple.
func formatStrftime(format string, p *parsedTuple) (string, error) {
	var out strings.Builder
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			out.WriteByte(format[i])
			continue
		}
		start := i
		i++
		if i >= len(format) {
			out.WriteByte('%')
			break
		}
		var flags byte
		width := 0
		for i < len(format) {
			c := format[i]
			switch {
			case c == '-' || c == '_' || c == '0' || c == '^':
				flags = c
				i++
			case c >= '1' && c <= '9':
				width = 0
				for i < len(format) && format[i] >= '0' && format[i] <= '9' {
					width = width*10 + int(format[i]-'0')
					i++
				}
			default:
				goto directive
			}
		}
	directive:
		if i >= len(format) {
			out.WriteString(format[start:])
			break
		}
		c := format[i]
		// Composite directives expand to their measured C-locale forms.
		var expansion string
		switch c {
		case 'c':
			expansion = "%a %b %e %H:%M:%S %Y"
		case 'x', 'D':
			expansion = "%m/%d/%y"
		case 'X', 'T':
			expansion = "%H:%M:%S"
		case 'r':
			expansion = "%I:%M:%S %p"
		case 'F':
			expansion = "%Y-%m-%d"
		case 'R':
			expansion = "%H:%M"
		}
		if expansion != "" {
			text, err := formatStrftime(expansion, p)
			if err != nil {
				return "", err
			}
			out.WriteString(text)
			continue
		}
		text, ok, err := formatTimeField(c, flags, width, p)
		if err != nil {
			return "", err
		}
		if !ok {
			out.WriteString(format[start : i+1])
			continue
		}
		out.WriteString(text)
	}
	return out.String(), nil
}
