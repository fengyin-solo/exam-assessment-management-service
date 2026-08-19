package report

type FinalizeExporter struct{ notices int }

func NewFinalizeExporter() *FinalizeExporter { return &FinalizeExporter{} }
func (x *FinalizeExporter) Notify()          { x.notices++ }
func (x *FinalizeExporter) Notices() int     { return x.notices }
func (x *FinalizeExporter) Sent() bool       { return x.notices == 1 }
