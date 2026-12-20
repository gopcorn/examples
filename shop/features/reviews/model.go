package reviews

type productReq struct {
	Product string `json:"product"`
}

type review struct {
	Author  string `json:"author"`
	Stars   int    `json:"stars"`
	Comment string `json:"comment"`
}
