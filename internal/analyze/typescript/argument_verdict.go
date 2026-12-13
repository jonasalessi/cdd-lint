package typescript

// functionArgumentQuestion is the doubt a name argument raises when there
// is a sign of a function but no proof.
const functionArgumentQuestion = "Is this argument a function? cdd sees a sign of one but no proof."

// verdict is what a name argument adds.
type verdict uint8

const (
	verdictNone verdict = iota
	verdictCount
	verdictDoubt
)

// argumentVerdict counts a name that provably holds a function and doubts
// one with a sign of a function: a function annotation, or no proof either
// way in the callback position of a known higher-order call. Any other
// name adds nothing.
func argumentVerdict(k bindingKind, callback bool) verdict {
	switch {
	case k == bindingFunction:
		return verdictCount
	case k == bindingSignal, k == bindingUnknown && callback:
		return verdictDoubt
	default:
		return verdictNone
	}
}

// aliasKind is the kind of a name annotated with a type: a sign when the
// type aliases a function type, a value otherwise.
func aliasKind(functionAlias bool) bindingKind {
	if functionAlias {
		return bindingSignal
	}
	return bindingValue
}
