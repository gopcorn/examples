package orders

// These types have the same JSON as the requests and answers of the other features.
// ideally, the contract should be a different package or repo so that the features can import them.
// and have uniform structs

type product struct {
	Price int64 `json:"price"`
}

type productReq struct {
	ID string `json:"id"`
}

type debitReq struct {
	User   string `json:"user"`
	Amount int64  `json:"amount"`
}
