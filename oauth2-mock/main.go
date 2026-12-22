package main

import (
	"crypto/rand"
	"crypto/rsa"
	"github.com/google/uuid"
	"github.com/kyma-project/networking-dev-tools/oauth2-mock/handlers/introspect"
	"github.com/kyma-project/networking-dev-tools/oauth2-mock/handlers/jwks"
	"github.com/kyma-project/networking-dev-tools/oauth2-mock/handlers/openIdConfig"
	"github.com/kyma-project/networking-dev-tools/oauth2-mock/handlers/token"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/penglongli/gin-metrics/ginmetrics"
)

func main() {
	r := gin.Default()
	m := ginmetrics.GetMonitor()

	m.SetMetricPath("/metrics")
	m.Use(r)

	readToken := uuid.New()
	noScopeToken := uuid.New()
	readWriteToken := uuid.New()

	issuerUrl, ok := os.LookupEnv("iss")
	if !ok {
		issuerUrl = "http://mock-oauth2.kyma-system.svc.cluster.local"
	}

	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}

	jwkFromKey, err := jwk.FromRaw(rsaKey)
	if err != nil {
		panic(err)
	}

	err = jwkFromKey.Set("kid", "1")
	if err != nil {
		panic(err)
	}

	err = jwkFromKey.Set("use", "sig")
	if err != nil {
		panic(err)
	}

	err = jwkFromKey.Set("alg", "RS256")
	if err != nil {
		panic(err)
	}

	publicKey, err := jwkFromKey.PublicKey()
	if err != nil {
		panic(err)
	}

	tokenHandler := token.NewHandler(readToken, readWriteToken, noScopeToken, issuerUrl, jwkFromKey)
	introspectHandler := introspect.NewHandler(readToken, readWriteToken, noScopeToken)
	jwksHandler := jwks.Handler{JWK: publicKey}
	openIdHandler := openIdConfig.Handler{Iss: issuerUrl}

	r.POST("/oauth2/token", tokenHandler.Handle)
	r.POST("/oauth2/introspect", introspectHandler.Handle)
	r.GET("/oauth2/certs", jwksHandler.Handle)
	r.GET("/.well-known/openid-configuration", openIdHandler.Handle)

	// Same address resolution as gin's r.Run(): PORT env if non-empty, else 8080.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		panic(err)
	}
}
