package decimal

type TYPEDecimalOwnedCache struct{ values map[string][]byte }
func NEWDecimalOwnedCache()*TYPEDecimalOwnedCache{return &TYPEDecimalOwnedCache{values:map[string][]byte{}}}
func (c *TYPEDecimalOwnedCache) Put(k string,v []byte){c.values[k]=v}
func (c *TYPEDecimalOwnedCache) Get(k string)[]byte{return c.values[k]}
