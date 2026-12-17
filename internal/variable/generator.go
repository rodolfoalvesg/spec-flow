package variable

import (
	"crypto/sha256"
	"fmt"
)

func generate(kind, name, seed, runID string) (string, error) {
	sum := sha256.Sum256(fmt.Appendf(nil, "%q/%q/%q/%q", seed, runID, name, kind))

	switch kind {
	case "email":
		return fmt.Sprintf("test-%x@example.com", sum[:12]), nil
	case "uuid":
		sum[6] = sum[6]&0x0f | 0x40
		sum[8] = sum[8]&0x3f | 0x80

		return fmt.Sprintf("%x-%x-%x-%x-%x", sum[:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16]), nil
	default:
		return "", ErrTemplate
	}
}
