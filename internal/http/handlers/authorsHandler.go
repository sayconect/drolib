package authorHandler

import (
	"drolib/internal/provider/authorsProvider"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AuthorRequestBody struct {
	FirstName string `json:"firstName" binding:"required"`
	LastName  string `json:"lastName" binding:"required"`
	Link      string `json:"link,omitempty"` //Q? should it be url.URL? and what about security
	Country   string `json:"country,omitempty"`
	Books     []uint `json:"books"`
}
type ConsultationDeleteGetReq struct {
	ID int `uri:"id" binding:"required"`
}
type AuthorHandler struct {
	provider *authorsProvider.AuthorProvider
}

func (h *AuthorHandler) New(provider *authorsProvider.AuthorProvider) *AuthorHandler {
	h.provider = provider
	return h
}

func (h *AuthorHandler) Add(c *gin.Context) {
	var author AuthorRequestBody
	if err := c.ShouldBindJSON(&author); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// TODO: validate the request body, check if the link is a valid URL and if the country is a valid country
	id, err := h.provider.Add(author.FirstName, author.LastName, author.Link, author.Country)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})

}
func (h *AuthorHandler) GetByID(c *gin.Context) {

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	res, err := h.provider.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	resj, err := json.Marshal(&res)
	if err != nil {
		fmt.Println(err.Error())
	}
	c.String(200, string(resj))
}
func (h *AuthorHandler) GetAll(c *gin.Context) {
	res, err := h.provider.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	resj, err := json.Marshal(&res)
	if err != nil {
		fmt.Println(err.Error())
	}
	c.String(200, string(resj))
}
func (h *AuthorHandler) Remove(c *gin.Context) {
	panic("implement me")
}
func (h *AuthorHandler) Update(c *gin.Context) {
	panic("implement me")
}
