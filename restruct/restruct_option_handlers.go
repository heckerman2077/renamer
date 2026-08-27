package restruct

import "strconv"

func applyOptions(s string, expandOpts expandOptions) string {
	if !expandOpts.set {
		// no options are set, do nothing
		return s
	}

	// all options current require the input string s to be convertible to int
	num, err := strconv.Atoi(s)
	if err != nil {
		// not convertible to int, cannot apply options
		return s
	}

	if expandOpts.offset != 0 {
		num += expandOpts.offset
	}

	numStr := strconv.Itoa(num)
	// numStr only consist of digits, every rune is byte addressable
	if len(numStr) < expandOpts.padToLength {
		lenToPad := expandOpts.padToLength - len(numStr)
		numStr = createZeroString(lenToPad) + numStr
	}
	return numStr
}

func createZeroString(len int) string {
	s := make([]byte, len)
	for i := range s {
		s[i] = '0'
	}
	return string(s)
}
