//go:build !windows

package host

import "lunabox/backend/appruntime"

func (r *Runtime) OpenFile(o appruntime.OpenDialogOptions) (string, error) {
	return r.open(o, false)
}
