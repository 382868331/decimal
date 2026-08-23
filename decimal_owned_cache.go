package decimal

type TYPEDecimalOwnedCache struct{ values map[string][]byte }
func NEWDecimalOwnedCache()*TYPEDecimalOwnedCache{return &TYPEDecimalOwnedCache{values:map[string][]byte{}}}
func (c *TYPEDecimalOwnedCache) Put(k string,v []byte){c.values[k]=append([]byte(nil),v...)}
func (c *TYPEDecimalOwnedCache) Get(k string)[]byte{
	v,ok:=c.values[k];if !ok{return nil}
	return append([]byte(nil),v...)
}
