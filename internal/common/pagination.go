package common

// APIMaxPageSize is the largest page size the Auth0 Teams list endpoints
// accept. Requests may ask for fewer, but not more.
const APIMaxPageSize = 50

// PageTake returns the page size to request for a list call given a max_results
// cap, or nil to use the server default. When a cap below the API's maximum
// page size is set, the request asks for exactly that many items so a small cap
// makes one small request instead of fetching a full page only to discard most
// of it. A cap of zero (no limit) or one at/above the page size uses the
// default paging.
func PageTake(maxResults int64) *int {
	if maxResults > 0 && maxResults < APIMaxPageSize {
		take := int(maxResults)
		return &take
	}
	return nil
}
