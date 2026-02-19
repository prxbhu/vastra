package routes

import (
	"vastra/middlewares"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {

	// Public routes
	server.POST("/signup", signup)
	server.POST("/login", login)

	// Public read routes
	server.GET("/users/:id", getProfile)
	server.GET("/users/:id/followers", getFollowers)
	server.GET("/users/:id/following", getFollowing)
	server.GET("/users/:id/activities", getUserActivities)
	server.GET("/users/:id/routes", getUserRoutes)

	server.GET("/activities/:id", getActivity)
	server.GET("/activities/:id/kudos", getActivityKudos)
	server.GET("/activities/:id/comments", getActivityComments)

	server.GET("/clubs", getClubs)
	server.GET("/clubs/:id", getClub)
	server.GET("/clubs/:id/members", getClubMembers)

	server.GET("/segments", getSegments)
	server.GET("/segments/:id", getSegment)
	server.GET("/segments/:id/leaderboard", getLeaderboard)

	server.GET("/routes/:id", getRoute)

	// Authenticated routes
	auth := server.Group("/")
	auth.Use(middlewares.Aunthenticate)

	// Profile
	auth.PUT("/profile", updateProfile)

	// Activities
	auth.POST("/activities", createActivity)
	auth.PUT("/activities/:id", updateActivity)
	auth.DELETE("/activities/:id", deleteActivity)
	auth.GET("/feed", getFeed)

	// Bikes
	auth.GET("/bikes", getUserBikes)
	auth.POST("/bikes", createBike)
	auth.PUT("/bikes/:id", updateBike)
	auth.DELETE("/bikes/:id", deleteBike)

	// Routes (cycling)
	auth.POST("/routes", createRoute)
	auth.PUT("/routes/:id", updateRoute)
	auth.DELETE("/routes/:id", deleteRoute)

	// Clubs
	auth.POST("/clubs", createClub)
	auth.POST("/clubs/:id/join", joinClub)
	auth.DELETE("/clubs/:id/leave", leaveClub)
	auth.GET("/my/clubs", getMyClubs)

	// Segments
	auth.POST("/segments", createSegment)
	auth.POST("/segment-efforts", createSegmentEffort)

	// Social
	auth.POST("/users/:id/follow", followUser)
	auth.DELETE("/users/:id/follow", unfollowUser)

	// Kudos
	auth.POST("/activities/:id/kudos", giveKudos)
	auth.DELETE("/activities/:id/kudos", removeKudos)

	// Comments
	auth.POST("/activities/:id/comments", addComment)
	auth.DELETE("/comments/:commentId", deleteComment)
}
