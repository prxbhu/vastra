package routes

import (
	"net/http"
	"strconv"
	"vastra/models"

	"github.com/gin-gonic/gin"
)

// @Summary      Create bike
// @Description  Add a new bike to the authenticated user's gear
// @Tags         Bikes
// @Accept       json
// @Produce      json
// @Param        body body models.Bike true "Bike payload"
// @Success      201  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Security     BearerAuth
// @Router       /bikes [post]
func createBike(context *gin.Context) {
	var bike models.Bike
	err := context.ShouldBindJSON(&bike)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse data"})
		return
	}

	bike.UserID = context.GetInt64("userId")
	err = bike.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not create bike"})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"message": "bike created", "bike": bike})
}

// @Summary      Get my bikes
// @Description  List all bikes for the authenticated user
// @Tags         Bikes
// @Produce      json
// @Success      200  {array}   models.Bike
// @Failure      500  {object}  map[string]any
// @Security     BearerAuth
// @Router       /bikes [get]
func getUserBikes(context *gin.Context) {
	userID := context.GetInt64("userId")
	bikes, err := models.GetBikesByUserID(userID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch bikes"})
		return
	}

	context.JSON(http.StatusOK, bikes)
}

// @Summary      Update bike
// @Description  Update an existing bike (owner only)
// @Tags         Bikes
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Bike ID"
// @Param        body body models.Bike true "Bike payload"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      403  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Security     BearerAuth
// @Router       /bikes/{id} [put]
func updateBike(context *gin.Context) {
	id, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}

	existing, err := models.GetBikeByID(id)
	if err != nil {
		context.JSON(http.StatusNotFound, gin.H{"message": "bike not found"})
		return
	}

	userID := context.GetInt64("userId")
	if existing.UserID != userID {
		context.JSON(http.StatusForbidden, gin.H{"message": "not authorized"})
		return
	}

	var bike models.Bike
	err = context.ShouldBindJSON(&bike)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse data"})
		return
	}

	bike.ID = id
	bike.UserID = userID
	err = bike.Update()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not update bike"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "bike updated"})
}

// @Summary      Delete bike
// @Description  Delete a bike (owner only)
// @Tags         Bikes
// @Produce      json
// @Param        id   path      int  true  "Bike ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      403  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Security     BearerAuth
// @Router       /bikes/{id} [delete]
func deleteBike(context *gin.Context) {
	id, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}

	existing, err := models.GetBikeByID(id)
	if err != nil {
		context.JSON(http.StatusNotFound, gin.H{"message": "bike not found"})
		return
	}

	userID := context.GetInt64("userId")
	if existing.UserID != userID {
		context.JSON(http.StatusForbidden, gin.H{"message": "not authorized"})
		return
	}

	err = existing.Delete()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not delete bike"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "bike deleted"})
}
