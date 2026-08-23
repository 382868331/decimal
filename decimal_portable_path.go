package decimal

import (
	"path"
)

func decimalPortablePath(base,name string) string {
	if base=="" { return path.Clean("/"+name) }
	return path.Join(base,name)
}
