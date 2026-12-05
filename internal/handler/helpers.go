package handler

func MakeErrResponse(status int, text string) *ErrResponse {
	return &ErrResponse{
		HTTPStatusCode: status,
		StatusText:     text,
	}
}
