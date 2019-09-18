package main

import (
	"bitbucket.org/project-alkemi/dr-discovery-service/internal/app/dr-discovery-service/api"
	"bitbucket.org/project-alkemi/dr-discovery-service/internal/app/dr-discovery-service/models"
	"bitbucket.org/project-alkemi/dr-discovery-service/internal/app/dr-discovery-service/util"
	"bitbucket.org/project-alkemi/dr-discovery-service/internal/app/dr-discovery-service/views"
	"encoding/gob"
	"github.com/getsentry/sentry-go"
	"github.com/gorilla/sessions"
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/sqlite"
	"github.com/labstack/echo-contrib/session"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	uuid "github.com/satori/go.uuid"
	"github.com/sirupsen/logrus"
	"html/template"
	"os"
	"strconv"
	"time"
	"flag"
)

func connectToDatabase(config *util.Configuration) (*gorm.DB, error) {

	database, databaseError := gorm.Open("sqlite3", "datacache.db")

	if databaseError != nil {
		return nil, databaseError
	}

	database.AutoMigrate(&models.UserModel{})
	database.AutoMigrate(&models.ServiceModel{})

	// Check to see if the default user exit
	util.CheckForDefaultUser(database, config)

	return database, nil

}

func init() {

	logrus.SetOutput(os.Stdout)

	logrus.SetLevel(logrus.InfoLevel)
}

// @title Alkemi - Data Relay Discovery Service
// @version 1.0
// @description This service provides and facilitates the service discovery

// @contact.name Raynaldo Rivera
// @contact.url https://alkemi.ai
// @contact.email royal@alkemi.ai

// @license.name Proprietary
// @license.url

// @host 127.0.0.1:7060
// @BasePath /
func main() {

	util.ShowBanner()

       prod := flag.Bool("prod", false, "Use '$go run ./cmd/... -prod' to set to true, changing default configuration file from 'dev.json' to 'config.json'")
        flag.Parse()
        var configFilename string
        if *prod {
                configFilename = "config.json"
        }else {
                configFilename = "dev.json"
        }


	config, configLoadError := util.LoadConfigurationFile(configFilename)

	if configLoadError != nil {
		logrus.Fatalf("failed to load app configuration; %v", configLoadError)
		os.Exit(1)
	}

	// Set the logrus config level
	if config.LogLevel == 0 {
		logrus.SetLevel(logrus.InfoLevel)
		logrus.Info("Log Level: Info")
	} else {
		logrus.SetLevel(logrus.DebugLevel)
		logrus.Info("Log Level: Debug")

	}

	databaseConnection, databaseError := connectToDatabase(config)

	if databaseError != nil {
		logrus.Error(databaseError, nil)
		sentry.CaptureException(databaseError)
		return
	} else {
		logrus.Info("Successfully connected to database")
	}

	// Create the data context
	dataContext := util.DataContext{}

	dataContext.Config = config
	dataContext.Database = databaseConnection

	sentrySetDSNError := sentry.Init(sentry.ClientOptions{
		Dsn: config.SentryUrl,
	})

	if sentrySetDSNError != nil {
		logrus.WithFields(logrus.Fields{}).Error(sentrySetDSNError)
	}

	// The service update function will remove services after 30 seconds of no checkin.
	// TODO: Move this to a nicer area
	go func() {

		for {

			var allServices []models.ServiceModel

			findError := dataContext.Database.Find(&allServices).Error

			if findError != nil {
				logrus.Error(findError)
				sentry.CaptureException(findError)
			}

			for _, element := range allServices {

				currentTime := time.Now().UTC()
				difference := currentTime.Sub(element.LastCheckIn)

				if difference.Seconds() >= float64(config.CheckInTimeout) {

					logrus.Info("Service (" + element.UUID + " - " + element.Alias + ") : Removed from registry due to checkin timeout")

					deleteError := dataContext.Database.Unscoped().Delete(&element).Error

					if deleteError != nil {
						logrus.Error(deleteError)
						sentry.CaptureException(deleteError)
					}

				}
			}

			time.Sleep(time.Duration(15) * time.Second)
		}

	}()

	e := echo.New()
	e.Debug = true

	// Register our custom app context
	e.Use(func(h echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			cc := &util.EndpointContext{Context: c, AppContext: &dataContext}
			return h(cc)
		}
	})

	e.Static("/static", "assets")

	e.Use(session.Middleware(sessions.NewCookieStore([]byte(uuid.NewV4().String()))))
	e.Use(middleware.Logger())

	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"*"},
		AllowCredentials: true,
		AllowMethods:     []string{echo.OPTIONS, echo.GET, echo.POST},
	}))

	templates := make(map[string]*template.Template)

	templates["login.html"] = template.Must(template.ParseFiles("templates/login.html", "templates/base.html"))
	templates["dashboard.html"] = template.Must(template.ParseFiles("templates/dashboard.html", "templates/base.html"))

	e.Renderer = &util.TemplateRegistry{
		Templates: templates,
	}

	gob.Register(models.UserModel{})

	e.HideBanner = true

	e.GET("/", views.RedirectView)
	e.GET("/login", views.LoginView)
	e.GET("/dashboard", views.DashboardView)

	e.GET("/action/logout", api.LogoutAction)
	e.POST("/action/login", api.LoginAction)

	e.POST("/v1/action/register_service", api.RegisterServiceAction)
	e.POST("/v1/action/unregister_service", api.UnRegisterServiceAction)
	e.GET("/v1/action/retrieve_services", api.RetrieveAllServicesAction)
	e.POST("/v1/action/service_check_in", api.ServiceCheckinAction)

	e.Logger.Fatal(e.Start(config.ListenIp + ":" + strconv.Itoa(config.ListenPort)))
}
