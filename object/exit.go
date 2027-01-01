package object

import "fmt"

type ExitError struct {
	Code int
}

func (e *ExitError) Error() string {
	return fmt.Sprintf("keluar dengan kode %d", e.Code)
}
