// Package cast is a suite of casting functions to speed up solutions.
// This is NOT idiomatic Go... but AOC isn't about that...
package cast

import (
	"fmt"
	"strconv"
)

// ToInt will cast a given arg into an int type.
// Supported types are:
//   - string
func ToInt(arg any) int {
	var val int
	switch v := arg.(type) {
	case string:
		var err error
		val, err = strconv.Atoi(v)
		if err != nil {
			panic("error converting string to int " + err.Error())
		}
	default:
		panic(fmt.Sprintf("unhandled type for int casting %T", arg))
	}
	return val
}

// ToString will cast a given arg into a string type.
// Supported types are:
//   - int
//   - byte
//   - rune
func ToString(arg any) string {
	var str string
	switch v := arg.(type) {
	case int:
		str = strconv.Itoa(v)
	case byte:
		str = string(rune(v))
	case rune:
		str = string(v)
	default:
		panic(fmt.Sprintf("unhandled type for string casting %T", arg))
	}
	return str
}

const (
	ASCIICodeCapA   = int('A') // 65
	ASCIICodeCapZ   = int('Z') // 90
	ASCIICodeLowerA = int('a') // 97
	ASCIICodeLowerZ = int('z') // 122
)

// ToASCIICode returns the ascii code of a given input
func ToASCIICode(arg any) int {
	var asciiVal int
	switch v := arg.(type) {
	case string:
		if len(v) != 1 {
			panic("can only convert ascii Code for string of length 1")
		}
		asciiVal = int(v[0])
	case byte:
		asciiVal = int(v)
	case rune:
		asciiVal = int(v)
	default:
		panic(fmt.Sprintf("unhandled type for ascii code %T", arg))
	}

	return asciiVal
}

// ASCIIIntToChar returns a one character string of the given int
func ASCIIIntToChar(code int) string {
	return string(rune(code))
}
