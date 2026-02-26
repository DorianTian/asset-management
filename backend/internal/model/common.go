package model

// PageRequest represents pagination parameters
type PageRequest struct {
	Page int `form:"page,default=1" json:"page"`
	Size int `form:"size,default=20" json:"size"`
}

func (p *PageRequest) Normalize() {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Size < 1 {
		p.Size = 20
	}
	if p.Size > 100 {
		p.Size = 100
	}
}

func (p *PageRequest) Offset() int {
	return (p.Page - 1) * p.Size
}

// PageResult represents a paginated response
type PageResult[T any] struct {
	List  []T   `json:"list"`
	Total int64 `json:"total"`
	Page  int   `json:"page"`
	Size  int   `json:"size"`
}

// ApiResponse is the unified API response format
type ApiResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func SuccessResponse(data interface{}) ApiResponse {
	return ApiResponse{Code: 0, Message: "success", Data: data}
}

func ErrorResponse(code int, message string) ApiResponse {
	return ApiResponse{Code: code, Message: message}
}
