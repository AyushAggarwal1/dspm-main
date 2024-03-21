package utils

import "strings"

func MaskString(data string) string {
	x := len(data)
	unmaskedLength := int(float32(x) * 0.25)
	maskedLength := x - unmaskedLength
	initialPart := data[0:unmaskedLength]
	maskedPart := strings.Repeat("*", maskedLength)
	return initialPart + maskedPart
}