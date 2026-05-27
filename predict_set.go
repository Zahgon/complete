package complete

// PredictSet expects specific set of terms, given in the options argument.
func PredictSet(options ...string) Predictor { _ = "STUB: not implemented"; return *new(Predictor) }

type predictSet []string

func (p predictSet) Predict(a Args) []string { _ = "STUB: not implemented"; return nil }
