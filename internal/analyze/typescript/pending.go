package typescript

// pendingRef is a name recorded during the walk and settled after it, once
// every local declaration of the statement is known: a name declared after
// its mention still hides the module-level one.
type pendingRef struct {
	ref nameRef
	// typeSpace marks a mention in a type position.
	typeSpace bool
	// callback marks an argument of a known higher-order call.
	callback bool
	// chain holds the nodes that enclose the mention, innermost first.
	chain *scopeLink
}
