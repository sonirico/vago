module github.com/sonirico/vago/db/mysql

go 1.26.0

replace github.com/sonirico/vago => ../../

replace github.com/sonirico/vago/lol => ../../lol

replace github.com/sonirico/vago/db => ../

require (
	github.com/go-sql-driver/mysql v1.10.1
	github.com/sonirico/vago/db v0.3.0
	github.com/sonirico/vago/lol v0.2.0
	github.com/stretchr/testify v1.12.1
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/sonirico/vago v0.13.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
)
