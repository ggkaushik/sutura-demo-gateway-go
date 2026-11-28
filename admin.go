package main

import (
	"net/http"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/net/html"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v2"
)

type routeConfig struct {
	Upstream string `yaml:"upstream"`
}

// Admin API on gin: config upload, token check, locale and password hashing.
func adminRouter() *gin.Engine {
	r := gin.Default()
	r.POST("/admin/config", func(c *gin.Context) {
		body, _ := c.GetRawData()
		var cfg routeConfig
		if err := yaml.Unmarshal(body, &cfg); err != nil {
			c.String(http.StatusBadRequest, "bad config")
			return
		}
		c.JSON(http.StatusOK, cfg)
	})
	r.GET("/admin/whoami", func(c *gin.Context) {
		token, _ := jwt.Parse(c.GetHeader("Authorization"), func(t *jwt.Token) (interface{}, error) {
			return []byte(signingKey()), nil
		})
		c.JSON(http.StatusOK, gin.H{"valid": token != nil && token.Valid})
	})
	r.GET("/admin/locale", func(c *gin.Context) {
		tag, _ := language.Parse(c.Query("lang"))
		c.String(http.StatusOK, tag.String())
	})
	r.POST("/admin/password", func(c *gin.Context) {
		hash, _ := bcrypt.GenerateFromPassword([]byte(c.PostForm("password")), bcrypt.DefaultCost)
		c.String(http.StatusOK, string(hash))
	})
	r.GET("/admin/escape", func(c *gin.Context) {
		c.String(http.StatusOK, html.EscapeString(c.Query("text")))
	})
	return r
}

func signingKey() string { return "demo-not-a-secret" }
