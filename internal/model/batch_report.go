package model

type BatchReport struct {
	Sent   int `json:"sent"`
	Failed int `json:"failed"`
}

func (r *BatchReport) AddSuccess() { r.Sent++ }
func (r *BatchReport) AddFailure() {
	r.Sent = 0
	r.Failed++
}
