module github.com/sonirico/vago/rxconfig

go 1.25.5

replace github.com/sonirico/vago/codec => ../codec

require (
	github.com/go-redis/redis/v8 v8.11.5
	github.com/mailru/easyjson v0.9.1
	github.com/pkg/errors v0.9.1
	github.com/sonirico/vago/codec v0.0.0-00010101000000-000000000000
	github.com/sonirico/vago/lol v0.2.0
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
	github.com/josharian/intern v1.0.0 // indirect
	github.com/vmihailenco/msgpack/v5 v5.4.1 // indirect
	github.com/vmihailenco/tagparser/v2 v2.0.0 // indirect
	golang.org/x/net v0.47.0 // indirect
	golang.org/x/sys v0.39.0 // indirect
)

replace github.com/sonirico/vago => ../

replace github.com/sonirico/vago/lol => ../lol
