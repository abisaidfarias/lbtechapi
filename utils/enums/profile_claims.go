package enums

const (
	CanReadMultibanda   = "canReadMultibanda"
	CanWriteMultibanda  = "canWriteMultibanda"
	CanDeleteMultibanda = "canDeleteMultibanda"

	CanReadShipmentControl   = "canReadShipmentControl"
	CanWriteShipmentControl  = "canWriteShipmentControl"
	CanDeleteShipmentControl = "canDeleteShipmentControl"

	// CanWriteTracking also guards the external responsibles (persons).
	CanWriteTracking = "canWriteTracking"

	// CanWriteHomologations (with an internal profile) uploads Test Result and Bugs Report.
	CanWriteHomologations = "canWriteHomologations"
)

// MultibandaProfileClaims lists the profile permissions for the Multibanda module.
var MultibandaProfileClaims = []string{
	CanReadMultibanda,
	CanWriteMultibanda,
	CanDeleteMultibanda,
}

// ShipmentControlProfileClaims lists the profile permissions for the Shipment Control module.
var ShipmentControlProfileClaims = []string{
	CanReadShipmentControl,
	CanWriteShipmentControl,
	CanDeleteShipmentControl,
}
