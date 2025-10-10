// txpool/rollup_adapter.go
package txpool

import "github.com/ava-labs/coreth/core"

type rollupAdapter struct{ p *TxPool }

func (a *rollupAdapter) RollupAndReset() core.MempoolRollupStats {
	r := a.p.RollupAndReset()

	rej := make(map[string]uint64, len(r.Rejected))
	for k, v := range r.Rejected { rej[string(k)] = v }

	drop := make(map[string]uint64, len(r.Dropped))
	for k, v := range r.Dropped { drop[string(k)] = v }

	return core.MempoolRollupStats{
		Pending: uint64(r.Pending),
		Queued:  uint64(r.Queued),
		Added:   r.Added,
		Rejected: rej,
		Dropped:  drop,
		TipP50:  r.TipP50,
		TipP90:  r.TipP90,
	}
}

func NewRollupProvider(p *TxPool) core.MempoolRollupProvider { return &rollupAdapter{p: p} }
