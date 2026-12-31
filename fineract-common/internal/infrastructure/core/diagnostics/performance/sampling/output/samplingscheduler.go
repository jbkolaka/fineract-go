package samplingoutput

import (
	"log"
	"reflect"
	"time"

	sampling "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/diagnostics/performance/sampling/core"
)

// SamplingScheduler periodically prints and resets the sampling data.
//
// In Java this is a @Component with @Conditional(SamplingEnabledCondition.class)
// and implements InitializingBean. Go has no conditional bean annotations or
// Spring TaskScheduler — gate registration on your SamplingEnabledCondition and
// schedule printAndResetPeriodically with a ticker/goroutine.
type SamplingScheduler struct {
	samplingServiceFactory *sampling.SamplingServiceFactory
	printer                *SamplingDataPrinter
	taskScheduler          TaskScheduler
	samplingConfiguration  *sampling.SamplingConfiguration
}

func NewSamplingScheduler(
	samplingServiceFactory *sampling.SamplingServiceFactory,
	printer *SamplingDataPrinter,
	taskScheduler TaskScheduler,
	samplingConfiguration *sampling.SamplingConfiguration,
) *SamplingScheduler {
	return &SamplingScheduler{
		samplingServiceFactory: samplingServiceFactory,
		printer:                printer,
		taskScheduler:          taskScheduler,
		samplingConfiguration:  samplingConfiguration,
	}
}

// AfterPropertiesSet schedules the periodic print-and-reset. In Java this is
// the InitializingBean lifecycle hook; call it explicitly during startup.
func (s *SamplingScheduler) AfterPropertiesSet() error {
	resetPeriodInSec := int64(s.samplingConfiguration.GetResetPeriod().Seconds())
	if resetPeriodInSec < 10 {
		log.Printf("warn: Reset period for sampling cannot be smaller than 10 seconds, setting back the minimum 10")
		resetPeriodInSec = 10
	}
	resetPeriod := time.Duration(resetPeriodInSec) * time.Second
	s.taskScheduler.Schedule(s.printAndResetPeriodically, resetPeriod, resetPeriod)
	return nil
}

func (s *SamplingScheduler) printAndResetPeriodically() {
	s.samplingServiceFactory.DoWithAll(func(serviceMap map[reflect.Type]sampling.SamplingService) {
		samplingDataMap := make(map[string]*sampling.SamplingData, len(serviceMap))
		for classType, service := range serviceMap {
			samplingDataMap[classType.String()] = service.GetSamplingData()
		}
		s.printer.Print(samplingDataMap)
		for _, service := range serviceMap {
			service.Reset()
		}
	})
}
