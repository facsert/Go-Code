package req


type JSONResponse struct {
	Content any    `json:"content"`
	Result  bool   `json:"result"`
	Msg     string `json:"msg"`
	Code    int    `json:"code"`
}

func NewJSONResponse(content any, msg string) *JSONResponse {
	return &JSONResponse{
        Content: content,
		Result: true,
		Msg: msg,
		Code: 200,
	}
}

func NewPassJson(content any, msg string)*JSONResponse {
	return &JSONResponse{
        Content: content,
		Result: true,
		Msg: msg,
		Code: 200,
	}
}

func NewErrJson(content any, msg string)*JSONResponse {
	return &JSONResponse{
        Content: content,
		Result: false,
		Msg: msg,
		Code: 200,
	}
}

func (r *JSONResponse)SetContent(c any) *JSONResponse {
	r.Content = c
	return r
}

func (r *JSONResponse)SetResult(result bool) *JSONResponse {
	r.Result = result
	return r
}

func (r *JSONResponse)SetMsg(msg string) *JSONResponse {
	r.Msg = msg
	return r
}

func (r *JSONResponse)SetCode(code int) *JSONResponse {
	r.Code = code
	return r
}