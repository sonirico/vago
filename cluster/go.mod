module github.com/sonirico/vago/cluster

go 1.25.3

require (
	github.com/go-redis/redis/v8 v8.11.5
	github.com/mailru/easyjson v0.9.1
	github.com/sonirico/vago v0.13.0
	github.com/sonirico/vago/lol v0.2.0
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
	github.com/josharian/intern v1.0.0 // indirect
	golang.org/x/net v0.47.0 // indirect
	golang.org/x/sys v0.39.0 // indirect
)

replace github.com/sonirico/vago => ../

replace github.com/sonirico/vago/lol => ../lol
