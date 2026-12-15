// Ported from sebastian/diff 9.0.1 (src/Exception/ConfigurationException.php),
// licensed under the BSD-3-Clause License. See NOTICE and LICENSES/BSD-3-Clause.txt.

package diff

import (
	"errors"
	"fmt"
)

// ErrConfiguration is returned when an output builder or configuration option
// has an invalid value. Corresponds to SebastianBergmann\Diff\ConfigurationException in PHP.
var ErrConfiguration = errors.New("invalid diff configuration")

// ConfigurationError describes an invalid builder option, matching PHP's
// SebastianBergmann\Diff\ConfigurationException message format.
type ConfigurationError struct {
	// Option is the name of the invalid option (using PHP's option names such as
	// "fromFile", "toFile", "contextLines", or "commonLineThreshold").
	Option string

	// Expected describes the constraint the option violated (for example "a string"
	// or "an int >= 0").
	Expected string

	// Got describes the rejected value (for example "<null>" or "integer#-2").
	Got string
}

// Error formats the configuration error identically to PHP's ConfigurationException.
func (e *ConfigurationError) Error() string {
	return fmt.Sprintf("Option %q must be %s, got %q.", e.Option, e.Expected, e.Got)
}

// Unwrap allows callers to match ConfigurationError with errors.Is(err, ErrConfiguration).
func (e *ConfigurationError) Unwrap() error {
	return ErrConfiguration
}
