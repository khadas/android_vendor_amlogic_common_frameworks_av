package sdkversion

import (
    "android/soong/android"
    "android/soong/cc"
)

func init() {
    android.RegisterModuleType("sdkversion_defaults", sdkversionDefaultsFactory)
}

func sdkversionDefaultsFactory() (android.Module) {
    module := cc.DefaultsFactory()
    android.AddLoadHook(module, sdkversionDefaults)
    return module
}

func sdkversionDefaults(ctx android.LoadHookContext) {
    type props struct {
        Cflags []string
    }
    p := &props{}
    p.Cflags = getCflags(ctx)
    ctx.AppendProperties(p)
}

func getCflags(ctx android.BaseContext) ([]string) {
    var cflags []string
    cflags = append(cflags, "-DANDROID_PLATFORM_SDK_VERSION="+ctx.Config().PlatformSdkVersion().String())
    return cflags
}
