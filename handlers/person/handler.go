package person

import (
	"net/http"

	domain "github.com/EstebanGitPro/motogo-backend/core/domain"
	"github.com/EstebanGitPro/motogo-backend/core/ports"
	"github.com/gin-gonic/gin"
)

type handler struct {
	personService ports.Service
}

func New(service ports.Service) *handler {
	return &handler{
		personService: service,
	}
}

func (h *handler) HandleError(c *gin.Context, err error) {
	switch err {
	case domain.ErrInvalidJSONFormat:
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid JSON format",
			"message": "The request body contains invalid JSON",
		})
	case domain.ErrDuplicateUser:
		c.JSON(http.StatusConflict, gin.H{
			"error":   "Duplicate user",
			"message": "A user with this email already exists",
		})
	case domain.ErrUserCannotSave:
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Cannot save user",
			"message": "An error occurred while saving the user",
		})
	case domain.ErrPersonNotFound:
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Person not found",
			"message": "The requested person was not found",
		})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Internal server error",
			"message": "An unexpected error occurred",
		})
	}
}
