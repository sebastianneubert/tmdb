package api

import (
	"maps"
	"net/url"
	"strconv"

	"github.com/sebastianneubert/tmdb/internal/parallel"
)

// otherPages requests the pages 2 to last of a list and returns them in this order. It stops at the
// first error.
func otherPages[R any](c *Client, apiPath string, params url.Values, last int) ([]R, error) {
	var numbers []int
	for page := 2; page <= last; page++ {
		numbers = append(numbers, page)
	}
	requests := parallel.NewAhead(numbers, func(page int) (response R, err error) {
		pageParams := maps.Clone(params)
		pageParams.Set("page", strconv.Itoa(page))
		req, err := c.createRequest(apiPath, pageParams)
		if err != nil {
			return response, err
		}
		err = c.doRequest(req, &response)
		return response, err
	})

	var pages []R
	for i := range numbers {
		page, err := requests.Next(len(numbers) - i)
		if err != nil {
			return nil, err
		}
		pages = append(pages, page)
	}
	return pages, nil
}
