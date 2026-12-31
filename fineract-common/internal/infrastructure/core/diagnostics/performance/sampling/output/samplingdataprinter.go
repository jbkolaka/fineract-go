package samplingoutput

import (
	"strconv"
	"log"
	"math"
	"sort"
	"strings"
	"time"

	sampling "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/diagnostics/performance/sampling/core"
)

// SamplingDataPrinter prints sampling data.
type SamplingDataPrinter struct{}

func NewSamplingDataPrinter() *SamplingDataPrinter {
	return &SamplingDataPrinter{}
}

// Print prints the sampling data for the given classes.
func (p *SamplingDataPrinter) Print(data map[string]*sampling.SamplingData) {
	if len(data) == 0 {
		return
	}
	parts := make([]string, 0, len(data))
	for className, samplingData := range data {
		formatted := p.getFormattedSamplingData(className, samplingData)
		if formatted != "" {
			parts = append(parts, formatted)
		}
	}
	logMsg := strings.Join(parts, "\n")
	if strings.TrimSpace(logMsg) != "" {
		log.Printf("info: %s", logMsg)
	}
}

func (p *SamplingDataPrinter) getFormattedSamplingData(className string, samplingData *sampling.SamplingData) string {
	if className == "" || samplingData == nil {
		return ""
	}
	timings := samplingData.Timings()
	if len(timings) == 0 {
		return ""
	}
	return "\nSampling data for " + className + "\n------------- \n" + p.getTimingsLog(timings) + "\n"
}

func (p *SamplingDataPrinter) getTimingsLog(timings map[string][]time.Duration) string {
	parts := make([]string, 0, len(timings))
	for key, durations := range timings {
		parts = append(parts, p.getSingleTimingLog(key, durations))
	}
	return strings.Join(parts, "\n")
}

func (p *SamplingDataPrinter) getSingleTimingLog(key string, durations []time.Duration) string {
	millis := make([]float64, 0, len(durations))
	for _, d := range durations {
		millis = append(millis, float64(d.Milliseconds()))
	}
	if len(millis) == 0 {
		return key + " with 0 data points -> 99th percentile: 0ms, average: 0ms, median: 0ms, lowest: 0ms"
	}
	percentile99 := percentile(millis, 99)
	average := average(millis)
	median := percentile(millis, 50)
	lowest := minFloat(millis)
	return key + " with " + strconv.Itoa(len(millis)) + " data points -> 99th percentile: " +
		strconv.FormatFloat(percentile99, 'f', 0, 64) + "ms, average: " +
		strconv.FormatFloat(average, 'f', 0, 64) + "ms, median: " +
		strconv.FormatFloat(median, 'f', 0, 64) + "ms, lowest: " +
		strconv.FormatFloat(lowest, 'f', 0, 64) + "ms"
}

func percentile(values []float64, p float64) float64 {
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	if len(sorted) == 1 {
		return sorted[0]
	}
	// Apache Commons Math StatUtils.percentile uses linear interpolation:
	// index = p/100 * (n - 1); result = sorted[floor(index)] + (index - floor(index)) * (sorted[ceil(index)] - sorted[floor(index)])
	pos := (p / 100) * float64(len(sorted)-1)
	lower := int(math.Floor(pos))
	upper := int(math.Ceil(pos))
	if lower == upper {
		return sorted[lower]
	}
	fraction := pos - float64(lower)
	return sorted[lower] + fraction*(sorted[upper]-sorted[lower])
}

func average(values []float64) float64 {
	if len(values) == 0 {
		return math.NaN()
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

func minFloat(values []float64) float64 {
	min := values[0]
	for _, v := range values[1:] {
		if v < min {
			min = v
		}
	}
	return min
}
