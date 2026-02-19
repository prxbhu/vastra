package routes

import (
	"net/http"
	"strconv"
	"vastra/models"

	"github.com/gin-gonic/gin"
)

// @Summary      Create segment
// @Description  Create a new road segment
// @Tags         Segments
// @Accept       json
// @Produce      json
// @Param        body body models.Segment true "Segment payload"
// @Success      201  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Security     BearerAuth
// @Router       /segments [post]
func createSegment(context *gin.Context) {
	var segment models.Segment
	err := context.ShouldBindJSON(&segment)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse data"})
		return
	}

	err = segment.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not create segment"})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"message": "segment created", "segment": segment})
}

// @Summary      List public segments
// @Description  Get all public segments
// @Tags         Segments
// @Produce      json
// @Success      200  {array}   models.Segment
// @Failure      500  {object}  map[string]any
// @Router       /segments [get]
func getSegments(context *gin.Context) {
	segments, err := models.GetAllSegments()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch segments"})
		return
	}

	context.JSON(http.StatusOK, segments)
}

// @Summary      Get segment by ID
// @Description  Get a single segment's details
// @Tags         Segments
// @Produce      json
// @Param        id   path      int  true  "Segment ID"
// @Success      200  {object}  models.Segment
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /segments/{id} [get]
func getSegment(context *gin.Context) {
	id, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}

	segment, err := models.GetSegmentByID(id)
	if err != nil {
		context.JSON(http.StatusNotFound, gin.H{"message": "segment not found"})
		return
	}

	context.JSON(http.StatusOK, segment)
}

// @Summary      Create segment effort
// @Description  Record a new effort on a segment
// @Tags         Segments
// @Accept       json
// @Produce      json
// @Param        body body models.SegmentEffort true "Segment effort payload"
// @Success      201  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Security     BearerAuth
// @Router       /segment-efforts [post]
func createSegmentEffort(context *gin.Context) {
	var effort models.SegmentEffort
	err := context.ShouldBindJSON(&effort)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse data"})
		return
	}

	effort.UserID = context.GetInt64("userId")
	err = effort.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not create segment effort"})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"message": "segment effort created", "effort": effort})
}

// @Summary      Get segment leaderboard
// @Description  Get the leaderboard for a segment (sorted by fastest time)
// @Tags         Segments
// @Produce      json
// @Param        id   path      int  true  "Segment ID"
// @Success      200  {array}   models.SegmentEffort
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Router       /segments/{id}/leaderboard [get]
func getLeaderboard(context *gin.Context) {
	segmentID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}

	efforts, err := models.GetLeaderboard(segmentID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch leaderboard"})
		return
	}

	context.JSON(http.StatusOK, efforts)
}
