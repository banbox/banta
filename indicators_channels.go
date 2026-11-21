package banta

import "math"

// Donchian returns upper, middle and lower channels, including the current
// bar in the rolling window. The output order is upper, middle, lower.
func Donchian(high, low *Series, period int) (*Series, *Series, *Series) {
	res := high.To("_donchian", pkey(ikey(low.ID), ikey(period)))
	if !res.Cached() {
		up, dn := math.NaN(), math.NaN()
		if period > 0 && high.Len() >= period && low.Len() >= period && !math.IsNaN(high.Get(0)) && !math.IsNaN(low.Get(0)) {
			up, dn = high.Get(0), low.Get(0)
			for i := 1; i < period; i++ {
				hi, lo := high.Get(i), low.Get(i)
				if math.IsNaN(hi) || math.IsNaN(lo) {
					up, dn = math.NaN(), math.NaN()
					break
				}
				if hi > up {
					up = hi
				}
				if lo < dn {
					dn = lo
				}
			}
		}
		if math.IsNaN(up) || math.IsNaN(dn) {
			res.Append([]float64{math.NaN(), math.NaN(), math.NaN()})
		} else {
			res.Append([]float64{up, (up + dn) / 2, dn})
		}
	}
	return res, res.Cols[0], res.Cols[1]
}

func DonchianPBand(high, low, close *Series, period int) *Series {
	r := close.To("_donchian_pband", pkey(ikey(high.ID), ikey(low.ID), ikey(period)))
	if !r.Cached() {
		u, _, d := Donchian(high, low, period)
		uv, dv := u.Get(0), d.Get(0)
		if !math.IsNaN(uv) && !math.IsNaN(dv) && uv != dv {
			r.Append((close.Get(0) - dv) / (uv - dv))
		} else {
			r.Append(math.NaN())
		}
	}
	return r
}

func KeltnerChannel(high, low, close *Series, period int, multiplier float64) (*Series, *Series, *Series) {
	k := pkey(ikey(high.ID), ikey(low.ID), ikey(period), fkey(multiplier))
	u := close.To("_kc_u", k)
	m := close.To("_kc_m", k)
	l := close.To("_kc_l", k)
	if !u.Cached() {
		if period < 1 {
			u.Append(math.NaN())
			m.Append(math.NaN())
			l.Append(math.NaN())
			return u, m, l
		}
		mv := EMA(close, period).Get(0)
		av := ATR(high, low, close, period).Get(0)
		m.Append(mv)
		if !math.IsNaN(mv) && !math.IsNaN(av) {
			u.Append(mv + multiplier*av)
			l.Append(mv - multiplier*av)
		} else {
			u.Append(math.NaN())
			l.Append(math.NaN())
		}
	}
	return u, m, l
}

func KeltnerWBand(high, low, close *Series, period int, mult float64) *Series {
	r := close.To("_keltner_wband", pkey(ikey(high.ID), ikey(low.ID), ikey(period), fkey(mult)))
	if !r.Cached() {
		u, m, d := KeltnerChannel(high, low, close, period, mult)
		mv := m.Get(0)
		if !math.IsNaN(mv) && mv != 0 {
			r.Append((u.Get(0) - d.Get(0)) / mv)
		} else {
			r.Append(math.NaN())
		}
	}
	return r
}

func PMAX(high, low, close *Series, period int, multiplier float64) (*Series, *Series) {
	k := pkey(ikey(high.ID), ikey(low.ID), ikey(period), fkey(multiplier))
	p := close.To("_pmax", k)
	d := close.To("_pmax_dir", k)
	if !p.Cached() {
		if period < 1 {
			p.Append(math.NaN())
			d.Append(math.NaN())
			return p, d
		}
		s, _ := p.More.(*pmaxState)
		if s == nil {
			s = &pmaxState{fu: math.NaN(), fl: math.NaN(), prevClose: math.NaN(), up: true}
			p.More = s
			p.DupMore = func(more interface{}) interface{} {
				cp := *more.(*pmaxState)
				return &cp
			}
		}
		mv := EMA(close, period).Get(0)
		av := ATR(high, low, close, period).Get(0)
		c := close.Get(0)
		if math.IsNaN(mv) || math.IsNaN(av) {
			s.prevClose = c
			p.Append(math.NaN())
			d.Append(math.NaN())
			return p, d
		}
		bu, bl := mv+multiplier*av, mv-multiplier*av
		if math.IsNaN(s.fu) {
			s.fu, s.fl = bu, bl
		} else {
			if bu < s.fu || s.prevClose > s.fu {
				s.fu = bu
			}
			if bl > s.fl || s.prevClose < s.fl {
				s.fl = bl
			}
			if s.up && mv < s.fl {
				s.up = false
			} else if !s.up && mv > s.fu {
				s.up = true
			}
		}
		s.prevClose = c
		if s.up {
			p.Append(s.fl)
			d.Append(1.0)
		} else {
			p.Append(s.fu)
			d.Append(-1.0)
		}
	}
	return p, d
}
