package xray

import (
	"bytes"
	"net"
	"testing"

	utls "github.com/refraction-networking/utls"
	xraytls "github.com/xtls/xray-core/transport/internet/tls"
)

func TestPQFingerprintsKeepClassicalKeyShare(t *testing.T) {
	cases := []struct {
		name      string
		wantGroup utls.CurveID
		wantPQ    bool
	}{
		{name: "chrome", wantGroup: utls.X25519, wantPQ: true},
		{name: "firefox", wantGroup: utls.X25519, wantPQ: true},
		{name: "hellochrome_120", wantGroup: utls.X25519, wantPQ: false},
		{name: "hellofirefox_120", wantGroup: utls.X25519, wantPQ: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fp := xraytls.GetFingerprint(tc.name)
			if fp == nil {
				t.Fatalf("GetFingerprint(%q) returned nil", tc.name)
			}

			c1, c2 := net.Pipe()
			defer c1.Close()
			defer c2.Close()

			uConn := utls.UClient(c1, &utls.Config{
				ServerName:         "example.com",
				InsecureSkipVerify: true,
			}, *fp)
			if err := uConn.BuildHandshakeState(); err != nil {
				t.Fatalf("BuildHandshakeState(%q): %v", tc.name, err)
			}

			keys := uConn.HandshakeState.State13.KeyShareKeys
			if keys == nil || keys.Ecdhe == nil {
				t.Fatalf("%q: classical KeyShareKeys.Ecdhe is nil (would break classical REALITY servers)", tc.name)
			}
			if (keys.MlkemEcdhe != nil) != tc.wantPQ {
				t.Fatalf("%q: KeyShareKeys.MlkemEcdhe != nil is %v, want %v", tc.name, keys.MlkemEcdhe != nil, tc.wantPQ)
			}

			var wireClassical []byte
			var hasMLKEM bool
			for _, ext := range uConn.Extensions {
				ks, ok := ext.(*utls.KeyShareExtension)
				if !ok {
					continue
				}
				for _, share := range ks.KeyShares {
					if share.Group == tc.wantGroup {
						wireClassical = share.Data
					}
					if share.Group == utls.X25519MLKEM768 {
						hasMLKEM = true
					}
				}
			}
			if wireClassical == nil {
				t.Fatalf("%q: KeyShareExtension missing classical group %v", tc.name, tc.wantGroup)
			}
			if !bytes.Equal(keys.Ecdhe.PublicKey().Bytes(), wireClassical) {
				t.Fatalf("%q: KeyShareKeys.Ecdhe public key does not match wire %v KeyShare", tc.name, tc.wantGroup)
			}
			if hasMLKEM != tc.wantPQ {
				t.Fatalf("%q: KeyShareExtension X25519MLKEM768 present is %v, want %v", tc.name, hasMLKEM, tc.wantPQ)
			}
		})
	}
}
