package generator

import (
	"fmt"
	"strings"

	"android/soong/android"
)

func lineageExpandVariables(ctx android.ModuleContext, in string) string {
	lineageVars := ctx.Config().VendorConfig("lineageVarsPlugin")

	out, err := android.Expand(in, func(name string) (string, error) {
		if lineageVars.IsSet(name) {
			return lineageVars.String(name), nil
		}
		// Built-in genrule variables (location/genDir) are resolved by the
		// android.Expand pass that runs after us in generator.go — leave them
		// literal so that pass can substitute them.
		if name == "genDir" || name == "location" || strings.HasPrefix(name, "location ") {
			return fmt.Sprintf("$(%s)", name), nil
		}
		// DIRTY FIX (2026-06-08, build-glue only): any other $(VAR) here is a
		// lineageVarsPlugin make-var that did not make it into soong.variables
		// on this tree (the lineageVarsPlugin VendorVars namespace comes out
		// empty during board-config export). Previously such names were restored
		// as literal "$(VAR)", which the later android.Expand pass rejects with
		// "unknown variable", failing soong bootstrap for generated_kernel_includes
		// / prebuilt_kernel_includes ($(TARGET_KERNEL_PLATFORM_TARGET),
		// $(KERNEL_BUILD_OUT_PREFIX)). Substitute the empty string instead: the
		// kernel-header genrules guard on `[ -n "$VAR" ]`, so an unset/empty value
		// correctly selects the prebuilt-kernel branch. No kernel/camera behavior
		// change — pure build plumbing for the USE_PREBUILT_KERNEL path.
		return "", nil
	})

	if err != nil {
		ctx.PropertyErrorf("%s: %s", in, err.Error())
		return ""
	}

	return out
}
