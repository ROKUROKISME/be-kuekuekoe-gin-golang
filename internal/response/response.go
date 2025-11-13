package response

type APIResponse struct {
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
	Source  string      `json:"source"`
	Status  bool        `json:"status"`
}
