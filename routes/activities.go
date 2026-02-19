package routes

import (
	"net/http"
	"strconv"
	"vastra/models"

	"github.com/gin-gonic/gin"
)

// @Summary      Create activity
// @Description  Record a new cycling activity
// @Tags         Activities
// @Accept       json
// @Produce      json
// @Param        body body models.Activity true "Activity payload"
// @Success      201  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Security     BearerAuth
// @Router       /activities [post]
func createActivity(context *gin.Context) {
	var activity models.Activity
	err := context.ShouldBindJSON(&activity)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse data"})
		return
	}

	activity.UserID = context.GetInt64("userId")
	err = activity.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not create activity: " + err.Error()})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"message": "activity created", "activity": activity})
}

// @Summary      Get activity by ID
// @Description  Get a single activity's details
// @Tags         Activities
// @Produce      json
// @Param        id   path      int  true  "Activity ID"
// @Success      200  {object}  models.Activity
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /activities/{id} [get]
func getActivity(context *gin.Context) {
	id, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}

	activity, err := models.GetActivityByID(id)
	if err != nil {
		context.JSON(http.StatusNotFound, gin.H{"message": "activity not found"})
		return
	}

	context.JSON(http.StatusOK, activity)
}

// @Summary      Get user's activities
// @Description  List all activities for a user
// @Tags         Activities
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {array}   models.Activity
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Router       /users/{id}/activities [get]
func getUserActivities(context *gin.Context) {
	userID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid user id"})
		return
	}

	activities, err := models.GetActivitiesByUserID(userID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch activities"})
		return
	}

	context.JSON(http.StatusOK, activities)
}

// @Summary      Update activity
// @Description  Update an existing activity (owner only)
// @Tags         Activities
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Activity ID"
// @Param        body body models.Activity true "Activity payload"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      403  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Security     BearerAuth
// @Router       /activities/{id} [put]
func updateActivity(context *gin.Context) {
	id, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}

	existing, err := models.GetActivityByID(id)
	if err != nil {
		context.JSON(http.StatusNotFound, gin.H{"message": "activity not found"})
		return
	}

	userID := context.GetInt64("userId")
	if existing.UserID != userID {
		context.JSON(http.StatusForbidden, gin.H{"message": "not authorized"})
		return
	}

	var activity models.Activity
	err = context.ShouldBindJSON(&activity)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse data"})
		return
	}

	activity.ID = id
	activity.UserID = userID
	err = activity.Update()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not update activity"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "activity updated"})
}

// @Summary      Delete activity
// @Description  Delete an activity (owner only)
// @Tags         Activities
// @Produce      json
// @Param        id   path      int  true  "Activity ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      403  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Security     BearerAuth
// @Router       /activities/{id} [delete]
func deleteActivity(context *gin.Context) {
	id, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}

	existing, err := models.GetActivityByID(id)
	if err != nil {
		context.JSON(http.StatusNotFound, gin.H{"message": "activity not found"})
		return
	}

	userID := context.GetInt64("userId")
	if existing.UserID != userID {
		context.JSON(http.StatusForbidden, gin.H{"message": "not authorized"})
		return
	}

	err = existing.Delete()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not delete activity"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "activity deleted"})
}

// @Summary      Get activity feed
// @Description  Get activities from users you follow
// @Tags         Activities
// @Produce      json
// @Success      200  {array}   models.Activity
// @Failure      500  {object}  map[string]any
// @Security     BearerAuth
// @Router       /feed [get]
func getFeed(context *gin.Context) {
	userID := context.GetInt64("userId")
	activities, err := models.GetFeedActivities(userID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch feed"})
		return
	}

	context.JSON(http.StatusOK, activities)
}
