package metadata

import (
	"fmt"
	"strings"
)

// String returns a human-readable representation of MD.
//
// Deprecated: retained for backward compatibility.
func (md MD) String() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "MD{")
	for k, v := range md {
		if sb.Len() > 3 {
			fmt.Fprintf(&sb, ", ")
		}
		fmt.Fprintf(&sb, "%s=[%s]", k, strings.Join(v, ", "))
	}
	fmt.Fprintf(&sb, "}")
	return sb.String()
}
