package cli

import "filippo.io/age"

type identityBox struct {
	id      *age.X25519Identity
	dir     string
	created bool
}
