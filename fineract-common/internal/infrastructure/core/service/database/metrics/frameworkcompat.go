package metrics

type Histogram interface {
	Observe(float64)
}
type Counter interface {
	Inc()
}
type GaugeFunc interface{}
type Registerer interface {
	MustRegister(...interface{})
	Unregister(...interface{})
}
type Labels map[string]string

type HistogramOpts struct {
	Name        string
	Help        string
	ConstLabels Labels
	Buckets     []float64
}
type CounterOpts struct {
	Name        string
	Help        string
	ConstLabels Labels
}
type GaugeOpts struct {
	Name        string
	Help        string
	ConstLabels Labels
}

func NewHistogram(opts HistogramOpts) Histogram { return nil }
func NewCounter(opts CounterOpts) Counter { return nil }
func NewGaugeFunc(opts GaugeOpts, fn func() float64) GaugeFunc { return nil }
