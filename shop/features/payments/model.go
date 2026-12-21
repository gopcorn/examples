package payments

import "errors"

// topup is what the payment provider sends.
type topup struct {
	Ref    string `json:"ref"`
	User   string `json:"user"`
	Amount int64  `json:"amount"`
}

func (t *topup) Validate() error {
	if t.Ref == "" || t.User == "" || t.Amount <= 0 {
		return errors.New("ref, user and amt required")
	}
	return nil
}

// creditReq has the same JSON as the request for wallet.credit
type creditReq struct {
	User   string `json:"user"`
	Amount int64  `json:"amount"`
}
