module github.com/sonirico/vago/db/sqlite

go 1.26.0

replace github.com/sonirico/vago => ../../

replace github.com/sonirico/vago/lol => ../../lol

replace github.com/sonirico/vago/db => ../

require (
	github.com/golang-migrate/migrate/v4 v4.19.1
	github.com/sonirico/vago/db v0.3.0
	github.com/sonirico/vago/lol v0.2.0
	github.com/stretchr/testify v1.12.1
	modernc.org/sqlite v1.62.0
)

require (
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/sonirico/vago v0.12.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/sys v0.49.0 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
)
