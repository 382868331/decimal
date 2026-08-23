package decimal

import (
	"testing"

)

func TestDecimalPortablePath(t *testing.T) {
	if got:=decimalPortablePath("api/v1","items"); got!="api/v1/items" { t.Fatalf("path=%q",got) }
}

func TestDecimalPortablePathCleansRepeatedSeparators(t *testing.T) {
	if got:=decimalPortablePath("api//v1/","/items"); got!="api/v1/items" { t.Fatalf("path=%q",got) }
}
