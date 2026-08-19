package report

type Exporter struct {
	gate   <-chan struct{}
	jobs   chan []string
	output chan []string
}

func NewExporter(gate <-chan struct{}) *Exporter {
	e := &Exporter{
		gate:   gate,
		jobs:   make(chan []string, 8),
		output: make(chan []string, 8),
	}
	go e.run()
	return e
}

func (e *Exporter) run() {
	for values := range e.jobs {
		<-e.gate
		e.output <- values
	}
}

func (e *Exporter) Queue(values []string) {
	snapshot := append([]string(nil), values...)
	e.jobs <- snapshot
}

func (e *Exporter) Output() <-chan []string {
	return e.output
}
