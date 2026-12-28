//go:build !linux && !darwin

package native

const Supported = false

func run(Options, func() error) error {
	return ErrUnsupported
}
