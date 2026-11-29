package diarization

import (
	"encoding/binary"
	"math"
	"os"

	"github.com/assavila-hub/whisper-plasma-queue-go/internal/exporters"
)

// DiarizeWav performs lightweight offline speaker diarization over 16kHz mono PCM WAV audio.
func DiarizeWav(wavPath string, segments []exporters.Segment) []string {
	labels := make([]string, len(segments))
	for i := range labels {
		labels[i] = "Speaker 1"
	}
	if len(segments) < 2 {
		return labels
	}

	samples, sampleRate, err := readWav16k(wavPath)
	if err != nil || len(samples) == 0 {
		return labels
	}

	type segVec struct {
		idx int
		vec [4]float64
	}
	var vecs []segVec
	for i, seg := range segments {
		sIdx := int(seg.Start * float64(sampleRate))
		eIdx := int(seg.End * float64(sampleRate))
		if sIdx < 0 {
			sIdx = 0
		}
		if eIdx > len(samples) {
			eIdx = len(samples)
		}
		if eIdx-sIdx < 400 {
			continue
		}
		vecs = append(vecs, segVec{idx: i, vec: extractFeatures(samples[sIdx:eIdx])})
	}
	if len(vecs) < 2 {
		return labels
	}

	// Find two farthest feature vectors as initial speaker centroids
	c0, c1 := vecs[0].vec, vecs[1].vec
	maxDist := -1.0
	for i := 0; i < len(vecs); i++ {
		for j := i + 1; j < len(vecs); j++ {
			d := distSq(vecs[i].vec, vecs[j].vec)
			if d > maxDist {
				maxDist = d
				c0 = vecs[i].vec
				c1 = vecs[j].vec
			}
		}
	}
	if maxDist < 0.02 {
		return labels
	}

	assign := make([]int, len(vecs))
	for iter := 0; iter < 15; iter++ {
		var sum0, sum1 [4]float64
		var cnt0, cnt1 int
		for i, sv := range vecs {
			if distSq(sv.vec, c0) <= distSq(sv.vec, c1) {
				assign[i] = 0
				for k := 0; k < 4; k++ {
					sum0[k] += sv.vec[k]
				}
				cnt0++
			} else {
				assign[i] = 1
				for k := 0; k < 4; k++ {
					sum1[k] += sv.vec[k]
				}
				cnt1++
			}
		}
		if cnt0 > 0 {
			for k := 0; k < 4; k++ {
				c0[k] = sum0[k] / float64(cnt0)
			}
		}
		if cnt1 > 0 {
			for k := 0; k < 4; k++ {
				c1[k] = sum1[k] / float64(cnt1)
			}
		}
	}

	remap := map[int]string{}
	for i, sv := range vecs {
		lbl, ok := remap[assign[i]]
		if !ok {
			lbl = "Speaker 1"
			if len(remap) == 1 {
				lbl = "Speaker 2"
			}
			remap[assign[i]] = lbl
		}
		labels[sv.idx] = lbl
	}
	return labels
}

func readWav16k(path string) ([]float64, int, error) {
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) < 44 {
		return nil, 16000, err
	}
	pcm := raw[44:]
	n := len(pcm) / 2
	samples := make([]float64, n)
	for i := 0; i < n; i++ {
		v := int16(binary.LittleEndian.Uint16(pcm[i*2 : i*2+2]))
		samples[i] = float64(v) / 32768.0
	}
	return samples, 16000, nil
}

func extractFeatures(slice []float64) [4]float64 {
	var energySum, zcrSum, lowDiff, highDiff float64
	n := float64(len(slice))
	for i := 0; i < len(slice); i++ {
		energySum += slice[i] * slice[i]
		if i > 0 {
			if (slice[i] >= 0) != (slice[i-1] >= 0) {
				zcrSum++
			}
			d := math.Abs(slice[i] - slice[i-1])
			highDiff += d
		}
		if i > 4 {
			lowDiff += math.Abs(slice[i] - slice[i-4])
		}
	}
	rms := math.Sqrt(energySum / n)
	zcr := zcrSum / n
	return [4]float64{rms * 5.0, zcr * 4.0, (highDiff / n) * 4.0, (lowDiff / n) * 4.0}
}

func distSq(a, b [4]float64) float64 {
	var s float64
	for i := 0; i < 4; i++ {
		d := a[i] - b[i]
		s += d * d
	}
	return s
}
