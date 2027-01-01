// Package lienradar exposes the certificate gate pointer for Lien Radar Offline - NYC Tax-Lien Commercial Parcel Screener.
package lienradar

const (
	SKU       = "t05-nyc-lien-radar"
	GateBase  = "https://determinationdata.com/statutory-desk/"
	DefaultSrc = "pkg_go_dev"
)

// GateURL builds the tracked certificate gate URL.
func GateURL(src string) string {
	if src == "" {
		src = DefaultSrc
	}
	return GateBase + "?sku=" + SKU + "&gate=certificate&src=" + src
}
