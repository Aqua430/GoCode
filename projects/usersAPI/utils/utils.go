package utils

import "strconv"

func ParseQuery(query string) (int, bool) {
	id, err := strconv.Atoi(query)
	if err != nil {
		return 0, false
	}
	return id, true
}
