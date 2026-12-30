package projects

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/raressamo/VulnBoard/internal/httpx"
)

const maxBodyBytes = 64 << 10

type categoryHandler struct {
	service *categoryService
}

func (h *categoryHandler) listPublic(c *gin.Context) {
	categories, err := h.service.list(c.Request.Context())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	response := make([]categoryResponse, 0, len(categories))
	for _, category := range categories {
		response = append(response, newCategoryResponse(category.Category))
	}
	httpx.Data(c, http.StatusOK, response)
}

func (h *categoryHandler) listAdmin(c *gin.Context) {
	categories, err := h.service.list(c.Request.Context())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	response := make([]adminCategoryResponse, 0, len(categories))
	for _, category := range categories {
		response = append(response, newAdminCategoryResponse(category))
	}
	httpx.Data(c, http.StatusOK, response)
}

func (h *categoryHandler) find(c *gin.Context) {
	id, err := httpx.ID(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	category, err := h.service.find(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Data(c, http.StatusOK, newAdminCategoryResponse(category))
}

func (h *categoryHandler) create(c *gin.Context) {
	var request categoryRequest
	if !bindJSON(c, &request) {
		return
	}
	category, err := h.service.create(c.Request.Context(), request.Name)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Data(c, http.StatusCreated, newCategoryResponse(category))
}

func (h *categoryHandler) rename(c *gin.Context) {
	id, err := httpx.ID(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var request categoryRequest
	if !bindJSON(c, &request) {
		return
	}
	category, err := h.service.rename(c.Request.Context(), id, request.Name)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Data(c, http.StatusOK, newCategoryResponse(category))
}

func (h *categoryHandler) remove(c *gin.Context) {
	id, err := httpx.ID(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := h.service.remove(c.Request.Context(), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func bindJSON(c *gin.Context, request any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	if err := c.ShouldBindJSON(request); err != nil {
		httpx.Fail(c, httpx.InvalidFields(nil))
		return false
	}
	return true
}
