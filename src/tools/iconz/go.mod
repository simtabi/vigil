// Throwaway module: rasterizes assets/vigil.svg to PNGs for the brand assets and
// the Windows binary icon. Kept separate so the main module's go.mod stays clean.
module vigil-iconz

go 1.26.0

toolchain go1.27.5

require (
	github.com/srwiley/oksvg v0.1.0
	github.com/srwiley/rasterx v0.0.0-20261128041338-3ef3aeed05cd
	github.com/tc-hib/winres v0.3.1
)

require (
	github.com/nfnt/resize v0.0.0-20180221191011-83c6a9932646 // indirect
	golang.org/x/image v0.49.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)
