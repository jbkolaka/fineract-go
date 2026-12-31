// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/DataEnricherProcessor.java
package service

// DataEnricherProcessor runs all registered enrichers against a source value.
type DataEnricherProcessor struct {
	Enrichers []DataEnricher[any]
}

// NewDataEnricherProcessor creates a processor with the given enrichers.
func NewDataEnricherProcessor(enrichers []DataEnricher[any]) *DataEnricherProcessor {
	if enrichers == nil {
		enrichers = []DataEnricher[any]{}
	}
	return &DataEnricherProcessor{Enrichers: enrichers}
}

// Enrich runs every enricher whose data type is supported by source.
func (p *DataEnricherProcessor) Enrich(source any) any {
	for _, enhancer := range p.Enrichers {
		if enhancer != nil && enhancer.IsDataTypeSupported(source) {
			enhancer.EnrichData(source)
		}
	}
	return source
}