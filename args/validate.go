package args

import "errors"

func Validate(port *int, origin *string) error {
	if *port < 0 {
		return errors.New("invalid port")
	}

	if origin == nil || *origin == "" {
		return errors.New("empty origin")
	}

	return nil
}
