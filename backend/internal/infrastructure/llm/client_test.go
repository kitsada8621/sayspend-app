package llm

import "testing"

func TestLinkLocalAddressesAreRefused(t *testing.T) {
	for address, refused := range map[string]bool{
		"169.254.169.254:80":       true, // cloud metadata
		"[fe80::1%eth0]:80":        true,
		"[::ffff:169.254.1.1]:443": true,
		"127.0.0.1:11434":          false,
		"192.168.1.20:8000":        false,
		"[::1]:11434":              false,
		"142.251.10.141:443":       false,
	} {
		if err := refuseLinkLocal("tcp", address, nil); (err != nil) != refused {
			t.Errorf("%s: %v", address, err)
		}
	}
}
