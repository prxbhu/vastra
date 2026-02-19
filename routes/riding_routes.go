package routes

import (
	"net/http"
	"strconv"
	"vastra/models"

	"github.com/gin-gonic/gin"
)

// @Summary      Create cycling route
// @Description  Save a new cycling route (premium feature)
// @Tags         Routes
// @Accept       json
// @Produce      json
// @Param        body body models.Route true "Route payload"
// @Success      201  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Security     BearerAuth
// @Router       /routes [post]
func createRoute(context *gin.Context) {
	var route models.Route
	err := context.ShouldBindJSON(&route)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse data"})
		return
	}

	route.UserID = context.GetInt64("userId")
	err = route.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not create route"})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"message": "route created", "route": route})
}

// @Summary      Get user's routes
// @Description  List all routes for a user
// @Tags         Routes
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {array}   models.Route
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Router       /users/{id}/routes [get]
func getUserRoutes(context *gin.Context) {
	userID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid user id"})
		return
	}

	routes, err := models.GetRoutesByUserID(userID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch routes"})
		return
	}

	context.JSON(http.StatusOK, routes)
}

// @Summary      Get route by ID
// @Description  Get a single route's details
// @Tags         Routes
// @Produce      json
// @Param        id   path      int  true  "Route ID"
// @Success      200  {object}  models.Route
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /routes/{id} [get]
func getRoute(context *gin.Context) {
	id, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}

	route, err := models.GetRouteByID(id)
	if err != nil {
		context.JSON(http.StatusNotFound, gin.H{"message": "route not found"})
		return
	}

	context.JSON(http.StatusOK, route)
}

// @Summary      Update route
// @Description  Update an existing route (owner only)
// @Tags         Routes
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Route ID"
// @Param        body body models.Route true "Route payload"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      403  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Security     BearerAuth
// @Router       /routes/{id} [put]
func updateRoute(context *gin.Context) {
	id, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}

	existing, err := models.GetRouteByID(id)
	if err != nil {
		context.JSON(http.StatusNotFound, gin.H{"message": "route not found"})
		return
	}

	userID := context.GetInt64("userId")
	if existing.UserID != userID {
		context.JSON(http.StatusForbidden, gin.H{"message": "not authorized"})
		return
	}

	var route models.Route
	err = context.ShouldBindJSON(&route)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse data"})
		return
	}

	route.ID = id
	route.UserID = userID
	err = route.Update()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not update route"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "route updated"})
}

// @Summary      Delete route
// @Description  Delete a route (owner only)
// @Tags         Routes
// @Produce      json
// @Param        id   path      int  true  "Route ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      403  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Security     BearerAuth
// @Router       /routes/{id} [delete]
func deleteRoute(context *gin.Context) {
	id, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}

	existing, err := models.GetRouteByID(id)
	if err != nil {
		context.JSON(http.StatusNotFound, gin.H{"message": "route not found"})
		return
	}

	userID := context.GetInt64("userId")
	if existing.UserID != userID {
		context.JSON(http.StatusForbidden, gin.H{"message": "not authorized"})
		return
	}

	err = existing.Delete()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not delete route"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "route deleted"})
}
