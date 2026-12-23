package plugin

import (
	_ "embed"
	"sync"

	"github.com/MoeForge/moejs"
)

//go:embed sdk_runtime.js
var lunaboxRuntimeJS string

var (
	sdkModuleOnce sync.Once
	sdkModule     *moejs.Module
	sdkModuleErr  error
)

func getLunaboxSDKModule() (*moejs.Module, error) {
	sdkModuleOnce.Do(func() {
		sdkModule, sdkModuleErr = moejs.Compile("lunabox", lunaboxRuntimeJS)
	})
	return sdkModule, sdkModuleErr
}
