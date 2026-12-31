package certificate

import "testing"

func TestProviderInterfaceExists(t *testing.T) {
	var _ Provider = nil
	_ = t
}
