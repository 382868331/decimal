package decimal

import (
	"testing"

)

func TestDecimalOwnedCache(t *testing.T){ c:=NEWDecimalOwnedCache();in:=[]byte("abc");c.Put("k",in);in[0]='x';if got:=string(c.Get("k"));got!="abc"{t.Fatalf("cached=%q",got)} }

func TestDecimalOwnedCacheReturnsIndependentCopy(t *testing.T){ c:=NEWDecimalOwnedCache();c.Put("k",[]byte("abc"));got:=c.Get("k");got[0]='x';if again:=string(c.Get("k"));again!="abc"{t.Fatalf("cached=%q",again)} }
