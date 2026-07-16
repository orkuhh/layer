package control

// Page is the active navigation page.
type Page int

const (
	PageLighting Page = iota
	PageKeys
	PageMacros
	PageSnapTap
	PageProfiles
	PageTFT
)

func (p Page) String() string {
	switch p {
	case PageLighting:
		return "Lighting"
	case PageKeys:
		return "Keys"
	case PageMacros:
		return "Macros"
	case PageSnapTap:
		return "Snap Tap"
	case PageProfiles:
		return "Profiles"
	case PageTFT:
		return "TFT"
	default:
		return "?"
	}
}
