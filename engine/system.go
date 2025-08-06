package engine

type System interface {
	Name() string
	Initialize(e *Engine)
	Update(e *Engine)
	Finalize(e *Engine)
}
