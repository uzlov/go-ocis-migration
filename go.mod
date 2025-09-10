module main

go 1.23.0

toolchain go1.23.12

require (
	github.com/davecgh/go-spew v1.1.1
	github.com/knadh/koanf/parsers/yaml v1.1.0
	github.com/knadh/koanf/providers/file v1.2.0
	github.com/knadh/koanf/v2 v2.2.2
	github.com/owncloud/libre-graph-api-go v1.0.5-0.20250217093259-fa3804be6c27
	github.com/skilld-labs/go-ocis-api v0.0.0-20250825164159-b33c96b7e6f0
	github.com/studio-b12/gowebdav v0.10.0
)

require (
	github.com/fsnotify/fsnotify v1.9.0 // indirect
	github.com/go-viper/mapstructure/v2 v2.4.0 // indirect
	github.com/knadh/koanf/maps v0.1.2 // indirect
	github.com/mitchellh/copystructure v1.2.0 // indirect
	github.com/mitchellh/reflectwalk v1.0.2 // indirect
	go.yaml.in/yaml/v3 v3.0.4 // indirect
	golang.org/x/sys v0.35.0 // indirect
)

replace github.com/studio-b12/gowebdav => github.com/skilld-labs/gowebdav v0.0.0-20250825104337-c6b4e034bb71
