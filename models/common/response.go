package common

type Options struct {
	Label string      `json:"label"`
	Value interface{} `json:"value"`
}
type ListResponse struct {
	Paginator Paginator   `json:"paginator"`
	List      interface{} `json:"list"`
}
type Paginator struct {
	Total int64 `json:"total"`
	Page  int   `json:"page"`
	Size  int   `json:"size"`
}
