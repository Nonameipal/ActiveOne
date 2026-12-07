package response

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"

	"ActiveOne/internal/errs"
)

// ParseID читает положительное число из пути ({id}).
func ParseID(r *http.Request, key string) (int64, error) {
	return parsePositiveInt(key, mux.Vars(r)[key])
}

// ParseOptionalQueryID читает необязательное положительное число из query (?departmentId=18).
func ParseOptionalQueryID(r *http.Request, key string) (*int64, error) {
	value := strings.TrimSpace(r.URL.Query().Get(key))
	if value == "" {
		return nil, nil
	}
	id, err := parsePositiveInt(key, value)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// ParsePage читает ?page=; по умолчанию 1.
func ParsePage(r *http.Request) (int, error) {
	value := strings.TrimSpace(r.URL.Query().Get("page"))
	if value == "" {
		return 1, nil
	}
	page, err := parsePositiveInt("page", value)
	return int(page), err
}

func ParseCSV(r *http.Request, key string) []string {
	var values []string
	for _, v := range strings.Split(r.URL.Query().Get(key), ",") {
		if v = strings.TrimSpace(v); v != "" {
			values = append(values, v)
		}
	}
	return values
}

func parsePositiveInt(key, value string) (int64, error) {
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%w: параметр %s должен быть положительным числом", errs.ErrInvalidRequestBody, key)
	}
	return n, nil
}
