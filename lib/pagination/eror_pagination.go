package pagination

import "errors"

var (
	errorMaxPage = errors.New("page number exceeds the maximum page count")
	errorPage    = errors.New("page must be greater than 0")
	// erorrPageEmpty   = errors.New("page is empty")
	// errorPageInvalid = errors.New("page is invalid, must be a number")
)
