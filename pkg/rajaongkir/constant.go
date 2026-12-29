package rajaongkir

import "go-fiber-starter/pkg/constant"

// COURIERS is kept here for backward compatibility. The canonical list lives
// in pkg/constant so pkg/utils can validate couriers without importing
// pkg/rajaongkir (which would create an import cycle).
var COURIERS = constant.COURIERS
