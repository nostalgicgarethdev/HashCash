package chain

// Resume starts a chain from a trusted recent window of blocks plus a UTXO/used-key/mempool
// snapshot (serverless testnet). Every new block and tx is still fully validated.
func Resume(tail []Block, bitsDiff uint8, utxos []UTXO, used []Hash, mempool []Tx) *Chain {
	c := &Chain{utxo: map[OutPoint]TxOut{}, used: map[Hash]bool{}, Bits: bitsDiff, Blocks: append([]Block(nil), tail...), Mempool: append([]Tx(nil), mempool...)}
	for _, u := range utxos {
		c.utxo[u.OutPoint] = u.TxOut
	}
	for _, a := range used {
		c.used[a] = true
	}
	return c
}

// Snapshot exports the live UTXO set, used one-time addresses and mempool.
func (c *Chain) Snapshot() ([]UTXO, []Hash, []Tx) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var us []UTXO
	for op, o := range c.utxo {
		us = append(us, UTXO{op, o})
	}
	var used []Hash
	for a := range c.used {
		used = append(used, a)
	}
	return us, used, append([]Tx(nil), c.Mempool...)
}
