package schema

type Response struct {
	Content any    `json:"content"`
	Result  bool   `json:"result"`
	Msg     string `json:"msg"`
	Code    int    `json:"code"`
}
