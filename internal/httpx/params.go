package httpx

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	maxPage  = 10000
	maxLimit = 50
)

func ID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, InvalidFields(map[string]string{"id": "Identificatorul nu este valid."})
	}
	return id, nil
}

func Paging(c *gin.Context) (page, limit int, err error) {
	if page, err = queryInt(c, "page", "1", maxPage); err != nil {
		return 0, 0, err
	}
	if limit, err = queryInt(c, "limit", "10", maxLimit); err != nil {
		return 0, 0, err
	}
	return page, limit, nil
}

func queryInt(c *gin.Context, name, fallback string, limit int) (int, error) {
	value, err := strconv.Atoi(c.DefaultQuery(name, fallback))
	if err != nil || value < 1 || value > limit {
		message := fmt.Sprintf("Trebuie să fie un număr între 1 și %d.", limit)
		return 0, InvalidFields(map[string]string{name: message})
	}
	return value, nil
}
