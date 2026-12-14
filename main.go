package main

import (
	"net/http"
	"os"
	"time"

	"github.com/TwiN/logr"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/janishutz/oidclogin"
	"github.com/studyphoenix/backend/config"
	"github.com/studyphoenix/backend/controller"
	"github.com/studyphoenix/backend/model"
	"github.com/studyphoenix/backend/util"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/memstore"
)

// @title StudyPhoenix backend
// @version         0.1.0
// @description.markdown
// @termsOfService  https://janishutz.com/legal/tos/
//
// @contact.name   Support
// @contact.url    https://github.com/studyphoenix/backend#readme
// @contact.email  support@janishutz.com
//
// @license.name  GNU Affero General Public License 3.0
// @license.url   https://www.gnu.org/licenses/agpl-3.0.en.html
// @schemes 	  http https
//
// @tag.name assets
// @tag.description Asset CRUD (assets are any type of file the user can upload)
//
// @tag.name chats
// @tag.description Chat CRUD, chat message CRUD
//
// @tag.name flashcards
// @tag.description Flashcard CRUD
//
// @tag.name subjects
// @tag.description Subjects CRUD, association of subtopics and assets
//
// @tag.name subtopics
// @tag.description Subtopics CRUD, association of other subtopics, chats and assets
//
// @tag.name user
// @tag.description User data retrieval and deletion
//
// @tag.name magic
// @tag.description Magic login via login links
//
// @BasePath  /
func main() {
	logr.SetThreshold(logr.LevelDebug)
	logr.Debug("Starting...")
	r := gin.Default()

	conf := config.Load()
	prod := os.Getenv("PROD") == "true"

	// Load templates
	r.LoadHTMLGlob("templates/*.tmpl")

	// ┌                                               ┐
	// │            Security configuration             │
	// └                                               ┘
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{conf.Urls.FrontendURL},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Api-Key"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	r.Use(util.DefaultHeaders)

	if !conf.TestingMode {
		r.Use(util.RateLimiter())
	}
	r.SetTrustedProxies(conf.Urls.TrustedProxies)

	// ┌                                               ┐
	// │                    Session                    │
	// └                                               ┘
	secret, ok := os.LookupEnv("SESSION_SECRET")
	if !ok {
		logr.Warn("Missing secret (SESSION_SECRET is unset), using unsafe default")
		secret = "secret"
	}
	store := memstore.NewStore([]byte(secret))
	if prod && !conf.TestingMode {
		store.Options(sessions.Options{
			Path:     "/",
			MaxAge:   86400,
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteLaxMode,
		})
	}

	r.Use(sessions.Sessions("session", store))

	// ┌                                               ┐
	// │               Routes, DB, Login               │
	// └                                               ┘
	db := model.Init(prod, &conf)
	oidclogin.ConfigureFull(r, conf.Urls.BackendURL, conf.Urls.DefaultRedirect, func(userid, name, email string, c *gin.Context) {
		user := db.UpdateOrCreateUser(userid, name)
		ses := sessions.Default(c)
		ses.Set("userid", user.ID)
		ses.Set("username", name)
		ses.Set("email", email)
		ses.Set("ethics", user.EthicsAgreed)
		err := ses.Save()
		if err != nil {
			logr.Debugf("Failed to save session for userId %d with error %v", user.ID, err)
		}
	}, true, nil, prod)

	// Routes
	c := controller.NewController(db)

	if conf.TestingMode {
		r.GET("/", oidclogin.EnsureLogin(false), func(c *gin.Context) {
			c.JSON(200, gin.H{"success": true})
		})
		util.SwitchUser(r, prod)
	} else {
		r.GET("/", func(c *gin.Context) {
			c.Redirect(307, "/swagger/index.html")
		})
	}

	c.AddRoutes(r)

	util.PrintStats(db)
	r.Run()
}
