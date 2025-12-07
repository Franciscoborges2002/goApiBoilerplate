package pagination_model

/*
This is the object to be returned
*/
type Pagination struct {
	Page     int
	PageSize int
	Total    *int64 `json:"total,omitempty"`
}
