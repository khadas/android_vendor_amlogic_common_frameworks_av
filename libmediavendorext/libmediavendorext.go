package libmediavendorext

import (
	"android/soong/android"
	"android/soong/cc"

	"github.com/google/blueprint/proptools"
)

func init() {
	android.RegisterModuleType("mediaext_defaults", mediaextDefaultsFactory)
}

func mediaextDefaultsFactory() android.Module {
	module := cc.DefaultsFactory()
	android.AddLoadHook(module, mediaextDefaults)

	return module
}

func mediaextDefaults(ctx android.LoadHookContext) {
	type props struct {
		System_ext_specific *bool
	}
	p := &props{}

	p.System_ext_specific = proptools.BoolPtr(true)
	ctx.AppendProperties(p)
}
