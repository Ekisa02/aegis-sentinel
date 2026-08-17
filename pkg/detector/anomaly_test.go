package detector

import "testing"

func TestAnomalyDetectorThreshold(t *testing.T) {
	d := NewAnomalyDetector(7.0)
	if d.Threshold() != 7.0 { t.Fatalf("threshold mismatch") }
}

func TestScoreIncreasesWithOutliers(t *testing.T) {
	d := NewAnomalyDetector(5.0)
	// Warm-up baseline
	for i := 0; i < 100; i++ {
		_, _ = d.Score(EventFeatures{SrcIP: "10.0.0.1", DstIP: "10.0.0.2", DstPort: 80, BytesIn: 1000, BytesOut: 900, Packets: 10, Duration: 50})
	}
	s1, _ := d.Score(EventFeatures{SrcIP: "10.0.0.1", DstIP: "10.0.0.2", DstPort: 80, BytesIn: 1200, BytesOut: 1100, Packets: 12, Duration: 60})
	s2, _ := d.Score(EventFeatures{SrcIP: "8.8.8.8", DstIP: "10.0.0.2", DstPort: 22, BytesIn: 200000, BytesOut: 180000, Packets: 2000, Duration: 5000})
	if s2 <= s1 { t.Fatalf("expected outlier score > baseline") }
}
