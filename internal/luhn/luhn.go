// Package luhn validates decimal order identifiers.
package luhn

// Valid checks the checksum without converting the identifier to an integer.
func Valid(n string) bool {
	sum := 0
	for i := range n {
		if n[i] < '0' || n[i] > '9' {
			return false
		}
		d := int(n[i] - '0')
		if (len(n)-i)%2 == 0 {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	return n != "" && sum%10 == 0
}
