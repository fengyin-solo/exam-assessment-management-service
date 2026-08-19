package report

type LifecycleExporter struct {
	stopped chan struct{}
	done    chan struct{}
}

func NewLifecycleExporter() *LifecycleExporter {
	return &LifecycleExporter{stopped: make(chan struct{}), done: make(chan struct{})}
}
func (x *LifecycleExporter) Stop()                 { close(x.stopped) }
func (x *LifecycleExporter) Finish()               { close(x.done) }
func (x *LifecycleExporter) Wait() <-chan struct{} { return x.done }
func (x *LifecycleExporter) Complete() bool {
	select {
	case <-x.done:
		return true
	default:
		return false
	}
}
