package common

type PageListRequest struct {
	Page int `form:"page"`
	Size int `form:"size"`
}

func (p *PageListRequest) InitDefault() {
	if p.Page == 0 {
		p.Page = 1
	}
	if p.Size == 0 {
		p.Size = 10
	}
	if p.Size > 300 {
		p.Size = 10
	}
}

type IdRequest struct {
	Id int `json:"id" form:"id" binding:"required"`
}
