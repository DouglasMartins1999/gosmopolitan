//go:build cosmo

package syscall

var (
	ValidateDarwinHostProcAttrForTest = validateDarwinHostProcAttr
	DarwinErrnoToCosmoForTest         = darwinErrnoToCosmo
	DarwinSignalFromCosmoForTest      = darwinSignalFromCosmo
)
