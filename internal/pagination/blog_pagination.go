package pagination

import (
	"errors"
	"fmt"
	"math"
)

func CreateOffSet(page, limit int) (int, error) {

	if page < 1 || limit < 1 || limit > 100 {
		return 0, errors.New("invalid pagination parameters")
	}

	offSet := (page - 1) * limit

	return offSet, nil

}

func GetTotalPages(totalBlogs, limit int) (int, error) {

	if limit <= 0 {
		return 0, errors.New("limit cannot be less than 0")
	}

	totalPages := int(math.Ceil(float64(totalBlogs) / float64(limit)))

	return totalPages, nil

}

func GeneratePaginationLinks(totalBlogs, limit, page int) (string, string, error) {

	totalPages, err := GetTotalPages(totalBlogs, limit)

	if err != nil {
		return "", "", err
	}

	var next string
	var previous string

	if page > totalPages && totalPages > 0 {
		return "", "", errors.New("page exceeds total pages")
	}

	if page < totalPages {
		next = fmt.Sprintf("http://127.0.0.1:3000/api/v1/blog/list?page=%d&limit=%d", page+1, limit)
	}

	if page > 1 {
		previous = fmt.Sprintf("http://127.0.0.1:3000/api/v1/blog/list?page=%d&limit=%d", page-1, limit)
	}

	return next, previous, nil

}
