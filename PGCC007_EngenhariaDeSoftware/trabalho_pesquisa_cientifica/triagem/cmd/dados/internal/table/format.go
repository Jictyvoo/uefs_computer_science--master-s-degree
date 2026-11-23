package table

import "strconv"

func Float(value float64) string {
	const floatBits = 64
	rounded, err := strconv.ParseFloat(strconv.FormatFloat(value, 'g', 10, floatBits), floatBits)
	if err != nil {
		return strconv.FormatFloat(value, 'f', -1, floatBits)
	}
	return strconv.FormatFloat(rounded, 'f', -1, floatBits)
}

func Ratio(part, whole int) string {
	if whole == 0 {
		return "0"
	}
	return Float(float64(part) / float64(whole))
}
