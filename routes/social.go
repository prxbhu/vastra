package routes

import (
	"net/http"
	"strconv"
	"vastra/models"

	"github.com/gin-gonic/gin"
)

// --- Followers ---

// @Summary      Follow user
// @Description  Follow another user
// @Tags         Social
// @Produce      json
// @Param        id   path      int  true  "User ID to follow"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Security     BearerAuth
// @Router       /users/{id}/follow [post]
func followUser(context *gin.Context) {
	followerID := context.GetInt64("userId")
	followingID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid user id"})
		return
	}

	if followerID == followingID {
		context.JSON(http.StatusBadRequest, gin.H{"message": "cannot follow yourself"})
		return
	}

	err = models.Follow(followerID, followingID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not follow user"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "followed"})
}

// @Summary      Unfollow user
// @Description  Unfollow a user
// @Tags         Social
// @Produce      json
// @Param        id   path      int  true  "User ID to unfollow"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Security     BearerAuth
// @Router       /users/{id}/follow [delete]
func unfollowUser(context *gin.Context) {
	followerID := context.GetInt64("userId")
	followingID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid user id"})
		return
	}

	err = models.Unfollow(followerID, followingID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not unfollow user"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "unfollowed"})
}

// @Summary      Get followers
// @Description  List users who follow the given user
// @Tags         Social
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {array}   models.Follower
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Router       /users/{id}/followers [get]
func getFollowers(context *gin.Context) {
	userID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid user id"})
		return
	}

	followers, err := models.GetFollowers(userID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch followers"})
		return
	}

	context.JSON(http.StatusOK, followers)
}

// @Summary      Get following
// @Description  List users that the given user follows
// @Tags         Social
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {array}   models.Follower
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Router       /users/{id}/following [get]
func getFollowing(context *gin.Context) {
	userID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid user id"})
		return
	}

	following, err := models.GetFollowing(userID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch following"})
		return
	}

	context.JSON(http.StatusOK, following)
}

// --- Kudos ---

// @Summary      Give kudos
// @Description  Give kudos to an activity
// @Tags         Kudos
// @Produce      json
// @Param        id   path      int  true  "Activity ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Security     BearerAuth
// @Router       /activities/{id}/kudos [post]
func giveKudos(context *gin.Context) {
	userID := context.GetInt64("userId")
	activityID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid activity id"})
		return
	}

	err = models.GiveKudos(userID, activityID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not give kudos"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "kudos given"})
}

// @Summary      Remove kudos
// @Description  Remove kudos from an activity
// @Tags         Kudos
// @Produce      json
// @Param        id   path      int  true  "Activity ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Security     BearerAuth
// @Router       /activities/{id}/kudos [delete]
func removeKudos(context *gin.Context) {
	userID := context.GetInt64("userId")
	activityID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid activity id"})
		return
	}

	err = models.RemoveKudos(userID, activityID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not remove kudos"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "kudos removed"})
}

// @Summary      Get activity kudos
// @Description  List all kudos on an activity
// @Tags         Kudos
// @Produce      json
// @Param        id   path      int  true  "Activity ID"
// @Success      200  {array}   models.Kudo
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Router       /activities/{id}/kudos [get]
func getActivityKudos(context *gin.Context) {
	activityID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid activity id"})
		return
	}

	kudos, err := models.GetKudosByActivityID(activityID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch kudos"})
		return
	}

	context.JSON(http.StatusOK, kudos)
}

// @Summary      Add comment
// @Description  Add a comment to an activity
// @Tags         Comments
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Activity ID"
// @Param        body body models.Comment true "Comment payload (only 'text' field needed)"
// @Success      201  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Security     BearerAuth
// @Router       /activities/{id}/comments [post]
func addComment(context *gin.Context) {
	activityID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid activity id"})
		return
	}

	var comment models.Comment
	err = context.ShouldBindJSON(&comment)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse data"})
		return
	}

	comment.UserID = context.GetInt64("userId")
	comment.ActivityID = activityID
	err = comment.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not add comment"})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"message": "comment added", "comment": comment})
}

// @Summary      Get activity comments
// @Description  List all comments on an activity
// @Tags         Comments
// @Produce      json
// @Param        id   path      int  true  "Activity ID"
// @Success      200  {array}   models.Comment
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Router       /activities/{id}/comments [get]
func getActivityComments(context *gin.Context) {
	activityID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid activity id"})
		return
	}

	comments, err := models.GetCommentsByActivityID(activityID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch comments"})
		return
	}

	context.JSON(http.StatusOK, comments)
}

// @Summary      Delete comment
// @Description  Delete a comment (owner only)
// @Tags         Comments
// @Produce      json
// @Param        commentId   path      int  true  "Comment ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Security     BearerAuth
// @Router       /comments/{commentId} [delete]
func deleteComment(context *gin.Context) {
	commentID, err := strconv.ParseInt(context.Param("commentId"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid comment id"})
		return
	}

	userID := context.GetInt64("userId")
	err = models.DeleteComment(commentID, userID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not delete comment"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "comment deleted"})
}
