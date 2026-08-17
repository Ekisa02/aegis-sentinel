package detector

import (
	"math"
	"net"
	"sync"
	"time"
)

type EventFeatures struct {
	SrcIP, DstIP string
	SrcPort, DstPort int
	Protocol string
	BytesIn, BytesOut float64
	Packets float64
	Duration float64 // ms
}

type OnlineStat struct {
	Count float64
	Mean  float64
	M2    float64
}

func (s *OnlineStat) Update(x float64) {
	s.Count++
	delta := x - s.Mean
	s.Mean += delta / s.Count
	s.M2 += delta * (x - s.Mean)
}

func (s *OnlineStat) Var() float64 {
	if s.Count < 2 { return 1.0 }
	v := s.M2 / (s.Count - 1)
	if v <= 0 { return 1.0 }
	return v
}

func (s *OnlineStat) Std() float64 { return math.Sqrt(s.Var()) }

// EWMA per key (e.g., src_ip) to detect bursts

type ewma struct { alpha float64; val float64; init bool }

func (e *ewma) Update(x float64) float64 {
	if !e.init { e.val = x; e.init = true; return e.val }
	e.val = e.alpha*x + (1-e.alpha)*e.val
	return e.val
}

// AnomalyDetector with online stats and heuristics

type AnomalyDetector struct {
	mu sync.Mutex
	th float64
	bytesIn OnlineStat
	bytesOut OnlineStat
	packets OnlineStat
	duration OnlineStat
	srcActivity map[string]*ewma
	dstActivity map[string]*ewma
	seenIPs map[string]struct{}
	seenPorts map[int]struct{}
	lastSeenSrc map[string]time.Time
	lastSeenDst map[string]time.Time
}

func NewAnomalyDetector(threshold float64) *AnomalyDetector {
	return &AnomalyDetector{
		th: threshold,
		srcActivity: make(map[string]*ewma),
		dstActivity: make(map[string]*ewma),
		seenIPs: make(map[string]struct{}),
		seenPorts: make(map[int]struct{}),
		lastSeenSrc: make(map[string]time.Time),
		lastSeenDst: make(map[string]time.Time),
	}
}

func (d *AnomalyDetector) Threshold() float64 { return d.th }

var commonPorts = map[int]struct{}{80:{},443:{},53:{},25:{},110:{},143:{},21:{},22:{},123:{},
	3306:{},5432:{},6379:{},27017:{},8080:{},8443:{},3389:{},5900:{},
}

func isPrivateIP(ip string) bool {
	parsed := net.ParseIP(ip)
	if parsed == nil { return false }
	privateBlocks := []string{"10.", "172.16.", "172.17.", "172.18.", "172.19.", "172.20.", "172.21.", "172.22.", "172.23.", "172.24.", "172.25.", "172.26.", "172.27.", "172.28.", "172.29.", "172.30.", "172.31.", "192.168."}
	for _, p := range privateBlocks { if len(ip) >= len(p) && ip[:len(p)] == p { return true } }
	return false
}

func (d *AnomalyDetector) zscore(os *OnlineStat, x float64) float64 {
	std := os.Std()
	if std == 0 { std = 1 }
	return (x - os.Mean) / std
}

func (d *AnomalyDetector) getEWMA(m map[string]*ewma, k string) *ewma {
	if e, ok := m[k]; ok { return e }
	e := &ewma{alpha: 0.3}
	m[k] = e
	return e
}

func (d *AnomalyDetector) Score(e EventFeatures) (float64, map[string]float64) {
	d.mu.Lock()
	defer d.mu.Unlock()

	// update activity
	srcE := d.getEWMA(d.srcActivity, e.SrcIP)
	dstE := d.getEWMA(d.dstActivity, e.DstIP)
	srcRate := srcE.Update(1.0)
	dstRate := dstE.Update(1.0)

	zIn := d.zscore(&d.bytesIn, e.BytesIn)
	zOut := d.zscore(&d.bytesOut, e.BytesOut)
	zPk := d.zscore(&d.packets, e.Packets)
	zDur := d.zscore(&d.duration, e.Duration)

	parts := map[string]float64{
		"z_bytes_in": math.Abs(zIn),
		"z_bytes_out": math.Abs(zOut),
		"z_packets": math.Abs(zPk),
		"z_duration": math.Abs(zDur),
	}

	// base score: sum of abs z-scores with diminishing returns
	base := math.Min(6.0, math.Abs(zIn)+math.Abs(zOut)+0.7*math.Abs(zPk)+0.5*math.Abs(zDur))

	// rare port heuristic
	rarePortBoost := 0.0
	if _, ok := commonPorts[e.DstPort]; !ok && e.DstPort > 0 {
		rarePortBoost += 0.8
	}
	parts["rare_port"] = rarePortBoost

	// new IP novelty
	novelty := 0.0
	if _, ok := d.seenIPs[e.SrcIP]; !ok { novelty += 0.7; d.seenIPs[e.SrcIP] = struct{}{} }
	if _, ok := d.seenIPs[e.DstIP]; !ok { novelty += 0.4; d.seenIPs[e.DstIP] = struct{}{} }
	parts["ip_novelty"] = novelty

	// burst detection: if source rate spikes vs its EWMA history (approx via delta)
	burst := 0.0
	if srcRate > 1.6 { burst += 0.6 }
	parts["src_burst"] = burst

	// external-to-internal sensitive port
	ext2int := 0.0
	if !isPrivateIP(e.SrcIP) && isPrivateIP(e.DstIP) {
		if e.DstPort == 22 || e.DstPort == 3389 || e.DstPort == 445 { ext2int += 0.9 }
	}
	parts["ext2int_sensitive"] = ext2int

	// update running stats after scoring to avoid immediate dilution
	d.bytesIn.Update(e.BytesIn)
	d.bytesOut.Update(e.BytesOut)
	d.packets.Update(e.Packets)
	d.duration.Update(e.Duration)

	score := base + rarePortBoost + novelty + burst + ext2int
	return score, parts
}
