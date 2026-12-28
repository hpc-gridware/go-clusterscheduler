module github.com/hpc-gridware/go-clusterscheduler/cmd/simulator

go 1.26.12

toolchain go1.27.5

replace github.com/hpc-gridware/go-clusterscheduler => ../..

require (
	github.com/hpc-gridware/go-clusterscheduler v0.0.0-20240826155740-e0d47e7b5d2d
	github.com/spf13/cobra v1.10.2
)

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/spf13/pflag v1.0.9 // indirect
)
