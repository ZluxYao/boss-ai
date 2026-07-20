package desktop

import _ "embed"

//go:embed assets/boss-ai.png
var appIcon []byte

// Icon 返回应用、窗口和托盘共用的品牌图标。
func Icon() []byte {
	return appIcon
}
