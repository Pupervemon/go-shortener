package api

// CreateShortLinkReq (DTO)
type CreateShortLinkReq struct {
	URL string `json:"url" binding:"required,url"`
}

// CreateShortLinkResp (VO)
type CreateShortLinkResp struct {
	Code      string `json:"code"`
	ShortURL  string `json:"short_url"`
	CreatedAt string `json:"created_at"` // 返回格式化好的时间，方便前端展示
}
