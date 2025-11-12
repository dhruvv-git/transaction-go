package logic

// ActionResult carries the outcome of a logic invocation.
type ActionResult struct {
	Status  int
	Body    interface{}
	Message string
	LogMsg  string
	LogArgs []interface{}
}
