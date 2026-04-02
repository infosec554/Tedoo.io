package response

// Response is a universal API response model
// @Description Universal API response structure
type Response struct {
	StatusCode  int    `json:"status_code"`
	Description string `json:"description"`
	Data        any    `json:"data,omitempty"`
}

type ListData struct {
	List any  `json:"list"`
	Meta Meta `json:"meta"`
}

// @Description Universal list response with meta
type ListResponse struct {
	StatusCode  int    `json:"status_code"`
	Description string `json:"description"`
	List        any    `json:"list,omitempty"`
	Meta        Meta   `json:"meta"`
}

// @Description Pagination meta info
type Meta struct {
	Total     int `json:"total"`
	Page      int `json:"page"`
	PageSize  int `json:"page_size"`
	PageCount int `json:"page_count"`
}

func Success(data any) Response {
	return Response{
		StatusCode:  200,
		Description: "Success",
		Data:        data,
	}
}

func Created(data any) Response {
	return Response{
		StatusCode:  201,
		Description: "Created",
		Data:        data,
	}
}

func Error(code int, desc string) Response {
	return Response{
		StatusCode:  code,
		Description: desc,
		Data:        nil,
	}
}

func SuccessList(list any, meta Meta) ListResponse {
	return ListResponse{
		StatusCode:  200,
		Description: "Success",
		List:        list,
		Meta:        meta,
	}
}
