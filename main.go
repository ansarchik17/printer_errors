package main

import "fmt"

func main() {
	s1 := "aaabbbbhaijjjm"
	s2 := "aaaxbbbbyyhwawiwjjjwwm"

	fmt.Println(PrinterError(s1))
	fmt.Println(PrinterError(s2))
}
func PrinterError(s string) string {
	errors := 0
	for _, ch := range s {
		if ch < 'a' || ch > 'm' {
			errors++
		}
	}
	return fmt.Sprintf("%d/%d", errors, len(s))
}
