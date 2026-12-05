package httpx

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// Paginate turns optional page/page_size query values into a page from 1
// and a size within [1, MaxPageSize].
func Paginate(page, pageSize *int32) (int32, int32) {
	p, s := int32(1), int32(DefaultPageSize)
	if page != nil && *page > 0 {
		p = *page
	}
	if pageSize != nil && *pageSize > 0 {
		s = min(*pageSize, MaxPageSize)
	}
	return p, s
}
