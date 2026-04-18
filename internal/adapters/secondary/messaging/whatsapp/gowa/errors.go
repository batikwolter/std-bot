package gowa

import "fmt"

func WrapAdapterError(action string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("gowa adapter %s: %w", action, err)
}
