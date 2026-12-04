package utility

import "errors"

// ErrSupplierAlreadyAssigned is returned when a supplier is already linked to a work package.
var ErrSupplierAlreadyAssigned = errors.New("supplier is already assigned to this work package")
