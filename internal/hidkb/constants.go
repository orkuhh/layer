package hidkb

const (
	VendorID  = 0x342D
	ProductID = 0xE410 // USB wired Onionite WL
	DonglePID = 0xE411

	UsagePageSet = 0xFF01
	UsageSet     = 0x01
	UsagePageGet = 0xFF00
	UsageGet     = 0xFF00

	Magic          = 0xAA
	CmdRead        = 16
	CmdReadLight   = 18
	CmdWriteKeys   = 34
	CmdWriteLight  = 35
	CmdWriteMacro  = 37
	CmdWriteFN     = 38
	CmdBeginWrite  = 48
	CmdEndWrite    = 49
	CmdFinish      = 2
	LightDataLen   = 23
	ReportSize     = 64
	PayloadOffset  = 8
	PayloadMax     = 56
)
