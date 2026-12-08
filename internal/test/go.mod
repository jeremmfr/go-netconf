module github.com/jeremmfr/go-netconf/internal/test

go 1.27.0

replace github.com/jeremmfr/go-netconf => ../../

require (
	github.com/google/go-cmp v0.7.0
	github.com/jeremmfr/go-netconf v0.0.0-00010101000000-000000000000
)

require (
	golang.org/x/crypto v0.60.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
)
