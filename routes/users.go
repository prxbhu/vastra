package routes

import (
	"net/http"
	"strconv"
	"vastra/dto"
	"vastra/models"
	"vastra/utils"

	"github.com/gin-gonic/gin"
)

// @Summary      Register a new user
// @Description  Create a new user account
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body dto.SignupRequest true "Signup payload"
// @Success      201  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Router       /signup [post]
func signup(context *gin.Context) {
	var req dto.SignupRequest
	err := context.ShouldBindJSON(&req)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse data"})
		return
	}

	user := models.User{
		Username:  req.Username,
		Email:     req.Email,
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		City:      req.City,
		State:     req.State,
		Country:   req.Country,
		Weight:    req.Weight,
	}

	err = user.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not create user: " + err.Error()})
		return
	}
	context.JSON(http.StatusCreated, gin.H{"message": "user created successfully", "user_id": user.ID})
}

// @Summary      Login
// @Description  Authenticate and get a JWT token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body dto.LoginRequest true "Login payload"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      401  {object}  map[string]any
// @Router       /login [post]
func login(context *gin.Context) {
	var req dto.LoginRequest
	err := context.ShouldBindJSON(&req)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse data"})
		return
	}

	user := models.User{
		Email:    req.Email,
		Password: req.Password,
	}

	err = user.ValidateCredentials()
	if err != nil {
		context.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
		return
	}

	token, err := utils.GenerateToken(user.Email, user.ID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "login successful", "token": token})
}

// @Summary      Get user profile
// @Description  Get a user's public profile by ID
// @Tags         Users
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  dto.UserProfileResponse
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /users/{id} [get]
func getProfile(context *gin.Context) {
	userID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid user id"})
		return
	}

	user, err := models.GetUserByID(userID)
	if err != nil {
		context.JSON(http.StatusNotFound, gin.H{"message": "user not found"})
		return
	}

	profile := dto.UserProfileResponse{
		ID:            user.ID,
		Username:      user.Username,
		Email:         user.Email,
		FirstName:     user.FirstName,
		LastName:      user.LastName,
		Bio:           user.Bio,
		ProfilePicURL: user.ProfilePicURL,
		City:          user.City,
		State:         user.State,
		Country:       user.Country,
		Weight:        user.Weight,
	}

	context.JSON(http.StatusOK, profile)
}

// @Summary      Update profile
// @Description  Update the authenticated user's profile
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        body body dto.UpdateProfileRequest true "Profile update payload"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Security     BearerAuth
// @Router       /profile [put]
func updateProfile(context *gin.Context) {
	userID := context.GetInt64("userId")

	var req dto.UpdateProfileRequest
	err := context.ShouldBindJSON(&req)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse data"})
		return
	}

	user := models.User{
		ID:            userID,
		FirstName:     req.FirstName,
		LastName:      req.LastName,
		Bio:           req.Bio,
		ProfilePicURL: req.ProfilePicURL,
		City:          req.City,
		State:         req.State,
		Country:       req.Country,
		Weight:        req.Weight,
	}

	err = user.UpdateProfile()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not update profile"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "profile updated"})
}
