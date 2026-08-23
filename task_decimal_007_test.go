package decimal

import "testing"

func TestTaskDecimal007Uint64Range(t *testing.T) {
 d:=NewFromUint64(^uint64(0)); if got,want:=d.String(),"18446744073709551615";got!=want{t.Fatalf("value=%s want=%s",got,want)}
}
