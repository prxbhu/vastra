package routes

import (
	"net/http"
	"strconv"
	"vastra/models"

	"github.com/gin-gonic/gin"
)

// @Summary      Create club
// @Description  Create a new club (creator becomes Owner)
// @Tags         Clubs
// @Accept       json
// @Produce      json
// @Param        body body models.Club true "Club payload"
// @Success      201  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Security     BearerAuth
// @Router       /clubs [post]
func createClub(context *gin.Context) {
	var club models.Club
	err := context.ShouldBindJSON(&club)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse data"})
		return
	}

	err = club.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not create club"})
		return
	}

	// Auto-add creator as Owner
	member := models.ClubMember{
		ClubID: club.ID,
		UserID: context.GetInt64("userId"),
		Role:   "Owner",
	}
	member.Save()

	context.JSON(http.StatusCreated, gin.H{"message": "club created", "club": club})
}

// @Summary      List public clubs
// @Description  Get all public clubs
// @Tags         Clubs
// @Produce      json
// @Success      200  {array}   models.Club
// @Failure      500  {object}  map[string]any
// @Router       /clubs [get]
func getClubs(context *gin.Context) {
	clubs, err := models.GetAllClubs()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch clubs"})
		return
	}

	context.JSON(http.StatusOK, clubs)
}

// @Summary      Get club by ID
// @Description  Get a single club's details
// @Tags         Clubs
// @Produce      json
// @Param        id   path      int  true  "Club ID"
// @Success      200  {object}  models.Club
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /clubs/{id} [get]
func getClub(context *gin.Context) {
	id, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}

	club, err := models.GetClubByID(id)
	if err != nil {
		context.JSON(http.StatusNotFound, gin.H{"message": "club not found"})
		return
	}

	context.JSON(http.StatusOK, club)
}

// @Summary      Join club
// @Description  Join a club as a Member
// @Tags         Clubs
// @Produce      json
// @Param        id   path      int  true  "Club ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Security     BearerAuth
// @Router       /clubs/{id}/join [post]
func joinClub(context *gin.Context) {
	clubID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}

	member := models.ClubMember{
		ClubID: clubID,
		UserID: context.GetInt64("userId"),
		Role:   "Member",
	}

	err = member.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not join club: " + err.Error()})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "joined club"})
}

// @Summary      Leave club
// @Description  Leave a club
// @Tags         Clubs
// @Produce      json
// @Param        id   path      int  true  "Club ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Security     BearerAuth
// @Router       /clubs/{id}/leave [delete]
func leaveClub(context *gin.Context) {
	clubID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}

	userID := context.GetInt64("userId")
	err = models.LeaveClub(clubID, userID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not leave club"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "left club"})
}

// @Summary      Get club members
// @Description  List all members of a club
// @Tags         Clubs
// @Produce      json
// @Param        id   path      int  true  "Club ID"
// @Success      200  {array}   models.ClubMember
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Router       /clubs/{id}/members [get]
func getClubMembers(context *gin.Context) {
	clubID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}

	members, err := models.GetClubMembers(clubID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch members"})
		return
	}

	context.JSON(http.StatusOK, members)
}

// @Summary      Get my clubs
// @Description  List clubs the authenticated user has joined
// @Tags         Clubs
// @Produce      json
// @Success      200  {array}   models.Club
// @Failure      500  {object}  map[string]any
// @Security     BearerAuth
// @Router       /my/clubs [get]
func getMyClubs(context *gin.Context) {
	userID := context.GetInt64("userId")
	clubs, err := models.GetUserClubs(userID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch clubs"})
		return
	}

	context.JSON(http.StatusOK, clubs)
}
