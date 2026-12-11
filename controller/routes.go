package controller

import (
	"github.com/TwiN/logr"
	"github.com/gin-gonic/gin"
	"github.com/janishutz/oidclogin"
	"github.com/studyphoenix/backend/docs"

	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func (c *Controller) AddRoutes(r *gin.Engine) {
	// Assets
	assets := r.Group("/assets", oidclogin.EnsureLogin(false))
	assets.PUT("create", c.CreateAsset)
	assets.DELETE("delete/:id", c.DeleteAsset)
	assets.GET("get/:id", c.GetAssetDetails)
	assets.GET("download/:id", c.DownloadAsset)
	assets.PATCH("update/:id", c.UpdateAssetDetails)
	assets.PUT("upload/:id", c.UploadAsset)
	assets.GET("search", c.QueryAssets)

	// Chats
	chats := r.Group("/chats", oidclogin.EnsureLogin(false))
	chats.PUT("create", c.CreateChat)
	chats.DELETE("delete/:id", c.DeleteChat)
	chats.GET("get/:id", c.GetChat)
	chats.PUT("messages/add/:id", c.AddChatMessageToChat)
	chats.DELETE("messages/delete/:id", c.DeleteChatMessage)
	chats.PATCH("messages/update/:id", c.UpdateChatMessage)
	chats.PATCH("update/:id", c.UpdateChat)
	chats.DELETE("clear/:id", c.ClearChatMessages)

	// Flashcards
	flashcards := r.Group("/flashcards", oidclogin.EnsureLogin(false))
	flashcards.PUT("create", c.CreateFlashcard)
	flashcards.PUT("bulk", c.BulkCreateFlashcard)
	flashcards.DELETE("delete/:id", c.DeleteFlashcard)
	flashcards.GET("get/:id", c.GetFlashcard)
	flashcards.GET("search", c.QueryFlashcards)
	flashcards.PATCH("update/:id", c.UpdateFlashcard)
	flashcards.PATCH("complete/:id", c.CompleteFlashcard)

	// Subjects
	subjects := r.Group("/subjects", oidclogin.EnsureLogin(false))
	subjects.PATCH("associate/assets/:id", c.AssociateAssetToSubject)
	subjects.PUT("create", c.CreateSubject)
	subjects.PATCH("deassociate/assets/:id", c.DeassociateAssetFromSubject)
	subjects.DELETE("delete/:id", c.DeleteSubject)
	subjects.GET("get/:id", c.GetSubject)
	subjects.GET("search", c.QuerySubjects)
	subjects.GET("techtree/get/:id", c.GetSubjectTechTree)
	subjects.PUT("techtree/create", c.BulkCreateSubjectTechTree)
	subjects.PATCH("update/:id", c.UpdateSubject)

	// Subtopics
	subtopics := r.Group("/subtopics", oidclogin.EnsureLogin(false))
	subtopics.PATCH("associate/assets/:id", c.AssociateAssetToSubtopic)
	subtopics.PATCH("associate/subtopics/:id", c.AssociateSubtopicToSubtopic)
	subtopics.PATCH("associate/flashcards/:id", c.AssociateFlashcardToSubtopic)
	subtopics.PATCH("associate/chats/:id", c.AssociateChatToSubtopic)
	subtopics.PUT("create", c.CreateSubtopic)
	subtopics.PATCH("deassociate/assets/:id", c.DeassociateAssetFromSubtopic)
	subtopics.PATCH("deassociate/subtopic/:id", c.DeassociateSubtopicFromSubtopic)
	subtopics.PATCH("deassociate/flashcards/:id", c.DeassociateFlashcardFromSubtopic)
	subtopics.PATCH("deassociate/chats/:id", c.DeassociateChatFromSubtopic)
	subtopics.DELETE("delete/:id", c.DeleteSubtopic)
	subtopics.GET("get/:id", c.GetSubtopic)
	subtopics.PATCH("update/:id", c.UpdateSubtopic)

	// Users
	users := r.Group("/user", oidclogin.EnsureLogin(false))
	users.GET("profile", c.GetUserProfile)
	users.GET("config", c.GetConfig)
	users.PATCH("config", c.StoreConfig)
	users.PUT("log", c.StoreLogs)
	users.POST("ethics-agree", c.MarkUserAsEthicsAgreed)

	// Magic
	magic := r.Group("/magic")
	if (*c.db.Config).ApiKey != nil {
		if (*c.db.Config).MagicRequiresLogin == nil || !*(*c.db.Config).MagicRequiresLogin {
			magic.PUT("/create", oidclogin.EnsureLogin(false), c.CreateUserWithMagicLink)
		} else {
			logr.Warn("Magic link creation requires no login and is only protected by the api key")
			magic.PUT("/create", c.CreateUserWithMagicLink)
		}
	} else {
		logr.Debug("Magic link creation disabled because the api key is not set")
	}
	magic.GET("/login", c.LoginUserUsingMagicLink)

	// ── Healthcheck ──────────────────────────────────────────────────
	r.GET("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"status": true}) })

	// ── Swagger ──────────────────────────────────────────────────────
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))
	docs.SwaggerInfo.BasePath = "/"

	logr.Info("\n\n\n==> API documentation available at http://localhost:8080/swagger/index.html <==\n\n\n")
}
