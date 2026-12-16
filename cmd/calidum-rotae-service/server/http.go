package server

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"

	"github.com/clubcedille/calidum-rotae-backend/cmd/calidum-rotae-service/config"
	_ "github.com/clubcedille/calidum-rotae-backend/cmd/calidum-rotae-service/docs"
	"github.com/clubcedille/calidum-rotae-backend/cmd/calidum-rotae-service/instrumentation"
	"github.com/clubcedille/calidum-rotae-backend/pkg/calidum"
	"github.com/clubcedille/logger"
	serverutils "github.com/clubcedille/server-utils"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const (
	ENV_CALIDUM_ROTAE_SERVICE_API_KEY = "CALIDUM_ROTAE_SERVICE_API_KEY"

	CALIDUM_ROTAE_TRACER_NAME = "calidum-rotae-tracer"

	EMAIL_POST_REQUEST       = "/email"
	DISCORD_POST_REQUEST     = "/discord"
	SHELL_POST_REQUEST       = "/command"
	CLUSTER_POST_REQUEST     = "/cluster"
	GITHUB_POST_REQUEST      = "/github"
	GITHUB_USER_POST_REQUEST = "/github/user"
	GITHUB_PR_POST_REQUEST   = "/github/prs"
	DEFAULT_POST_REQUEST     = "/"

	DISCORD_RPC_FUNC = "SendDiscordRpcRequest"
	EMAIL_RPC_FUNC   = "SendEmailRpcRequest"
	SHELL_RPC_FUNC   = "SendShellRpcRequest"
	CLUSTER_RPC_FUNC = "SendClusterRpcRequest"

	REQUEST_DEPLOYMENT_RPC_FUNC = "RequestDeployment"
	ADD_CEDILLE_USER_RPC_FUNC   = "AddCedilleUser"
	FETCH_PR_RPC_FUNC           = "FetchPR"

	DISCORD_END_OF_SPAN   = "Discord message sent!"
	EMAIL_END_OF_SPAN     = "Email sent!"
	SHELL_END_OF_SPAN     = "Shell command sent!"
	CLUSTER_END_OF_SPAN   = "Cluster resources fetched!"
	GITHUB_END_OF_SPAN    = "Github workflow triggered!"
	GITHUB_PR_END_OF_SPAN = "Github pull requests fetched!"
	OK_SPAN               = "HTTP request sent!"

	grpcStatusCode string = "rpc.grpc.status_code"
)

func InitHTTPServerFromViper(ctx context.Context, v *viper.Viper, services calidum.CalidumClient) (*serverutils.HttpServer, error) {
	addr := fmt.Sprintf(":%d", v.GetUint32(config.FlagPort))

	// HTTP Server configuration
	httpServer := &http.Server{}
	httpServer.Addr = addr
	httpServer.Handler = initHTTPServerHandler(ctx, v, services)

	return serverutils.NewHttpServer(httpServer), nil
}

func initHTTPServerHandler(ctx context.Context, v *viper.Viper, services calidum.CalidumClient) *gin.Engine {
	g := gin.New()
	ctxLogger := logger.NewFromContextOrDefault(ctx)

	// Middlewares configuration
	g.Use(logger.HTTPLoggerMiddleware(ctxLogger))

	// CORS configuration
	corsConfig := setupCorsConfig(v)
	g.Use(cors.New(corsConfig))

	// Create the calidum rotae tracer
	calidumRotaeTracer := instrumentation.Traces{}
	calidumRotaeTracer.CalidumRotaeTracer = otel.Tracer(CALIDUM_ROTAE_TRACER_NAME)

	// Serve the generated OpenAPI documentation and Swagger UI.
	g.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	g.POST("/", func(g *gin.Context) { defaultPostRequest(g, services, calidumRotaeTracer) })
	g.POST(DISCORD_POST_REQUEST, func(g *gin.Context) { discordPostRequest(g, services, calidumRotaeTracer) })
	g.POST(EMAIL_POST_REQUEST, func(g *gin.Context) { emailPostRequest(g, services, calidumRotaeTracer) })
	g.POST(SHELL_POST_REQUEST, func(g *gin.Context) { shellPostRequest(g, services, calidumRotaeTracer) })
	g.POST(GITHUB_POST_REQUEST, func(g *gin.Context) { githubPostRequest(g, services, calidumRotaeTracer) })
	g.POST(GITHUB_USER_POST_REQUEST, func(g *gin.Context) { githubUserPostRequest(g, services, calidumRotaeTracer) })
	g.POST(GITHUB_PR_POST_REQUEST, func(g *gin.Context) { githubPRPostRequest(g, services, calidumRotaeTracer) })
	g.POST(CLUSTER_POST_REQUEST, func(g *gin.Context) { clusterPostRequest(g, services, calidumRotaeTracer) })

	return g
}

func getRequestBody(g *gin.Context, httpSpan trace.Span) ([]byte, error) {
	body, err := io.ReadAll(g.Request.Body)
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		httpSpan.SetAttributes(attribute.Int("http.status_code", 500))
		httpSpan.RecordError(err)
		httpSpan.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	return body, nil
}

func authenticationIsValid(g *gin.Context, httpSpan trace.Span) bool {
	providedAPIKey := g.GetHeader("X-API-KEY")
	apiKey, found := os.LookupEnv(ENV_CALIDUM_ROTAE_SERVICE_API_KEY)
	if !(found && providedAPIKey == apiKey) {
		g.JSON(http.StatusUnauthorized, gin.H{"error": "401 Unauthorized"})
		unauthorizedError := fmt.Errorf("error: 401 Unauthorized")
		httpSpan.SetAttributes(attribute.Int("http.status_code", 401))
		httpSpan.RecordError(unauthorizedError)
		httpSpan.SetStatus(codes.Error, unauthorizedError.Error())
		return false
	}

	return true
}

func setupCorsConfig(v *viper.Viper) cors.Config {
	allowedDomains := v.GetStringSlice(config.FlagAllowedDomains)
	return cors.Config{
		AllowOriginFunc:  CorsOriginFilter(allowedDomains),
		AllowMethods:     []string{"POST", "GET", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "X-API-KEY"},
		AllowCredentials: true,
	}
}

func CorsOriginFilter(allowedDomains []string) func(string) bool {
	return func(origin string) bool {
		for _, allowed := range allowedDomains {
			if allowed == origin {
				return true
			}

			if strings.Contains(allowed, "*") {
				// Convert wildcard domain to a regular expression
				pattern := "^" + strings.ReplaceAll(regexp.QuoteMeta(allowed), "\\*", ".*") + "$"
				match, _ := regexp.MatchString(pattern, origin)
				if match {
					return true
				}
			}
		}
		return false
	}
}

func sendEmailRpcRequestWithSpan(ctx context.Context, g *gin.Context, body []byte, tracer instrumentation.Traces, services calidum.CalidumClient) context.Context {
	ctx, emailProviderGrpcSpan := tracer.GrpcSpan(ctx, EMAIL_RPC_FUNC, EMAIL_RPC_FUNC, instrumentation.EMAIL_PROVIDER_SERVICE)
	defer emailProviderGrpcSpan.End()

	err := services.SendEmailRpcRequest(ctx, body)
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		emailProviderGrpcSpan.SetAttributes(attribute.Int(grpcStatusCode, 500))
		emailProviderGrpcSpan.RecordError(err)
		emailProviderGrpcSpan.SetStatus(codes.Error, err.Error())
	} else {
		emailProviderGrpcSpan.SetStatus(codes.Ok, EMAIL_END_OF_SPAN)
	}

	return ctx
}

func sendDiscordRpcRequestWithSpan(ctx context.Context, g *gin.Context, body []byte, tracer instrumentation.Traces, services calidum.CalidumClient) context.Context {
	ctx, discordGrpcSpan := tracer.GrpcSpan(ctx, DISCORD_RPC_FUNC, DISCORD_RPC_FUNC, instrumentation.DISCORD_PROVIDER_SERVICE)
	defer discordGrpcSpan.End()

	err := services.SendDiscordRpcRequest(ctx, body)
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		discordGrpcSpan.SetAttributes(attribute.Int(grpcStatusCode, 500))
		discordGrpcSpan.RecordError(err)
		discordGrpcSpan.SetStatus(codes.Error, err.Error())
	} else {
		discordGrpcSpan.SetStatus(codes.Ok, DISCORD_END_OF_SPAN)
	}

	return ctx
}

func sendShellRpcRequestWithSpan(ctx context.Context, g *gin.Context, body []byte, tracer instrumentation.Traces, services calidum.CalidumClient) context.Context {
	ctx, shellGrpcSpan := tracer.GrpcSpan(ctx, SHELL_RPC_FUNC, SHELL_RPC_FUNC, instrumentation.SHELL_PROVIDER_SERVICE)
	defer shellGrpcSpan.End()

	response, err := services.SendShellRpcRequest(ctx, body)
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		shellGrpcSpan.SetAttributes(attribute.Int(grpcStatusCode, 500))
		shellGrpcSpan.RecordError(err)
		shellGrpcSpan.SetStatus(codes.Error, err.Error())
	} else {
		g.JSON(http.StatusOK, gin.H{"response": string(response)})
		shellGrpcSpan.SetStatus(codes.Ok, SHELL_END_OF_SPAN)
	}

	return ctx
}

func sendClusterRpcRequestWithSpan(ctx context.Context, g *gin.Context, body []byte, tracer instrumentation.Traces, services calidum.CalidumClient) context.Context {
	ctx, clusterGrpcSpan := tracer.GrpcSpan(ctx, CLUSTER_RPC_FUNC, CLUSTER_RPC_FUNC, instrumentation.CLUSTER_PROVIDER_SERVICE)
	defer clusterGrpcSpan.End()

	response, err := services.SendClusterRpcRequest(ctx, body)
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		clusterGrpcSpan.SetAttributes(attribute.Int(grpcStatusCode, 500))
		clusterGrpcSpan.RecordError(err)
		clusterGrpcSpan.SetStatus(codes.Error, err.Error())
	} else {
		g.JSON(http.StatusOK, gin.H{"response": string(response)})
		clusterGrpcSpan.SetStatus(codes.Ok, CLUSTER_END_OF_SPAN)
	}

	return ctx
}

func sendGithubRpcRequestWithSpan(ctx context.Context, g *gin.Context, body []byte, tracer instrumentation.Traces, services calidum.CalidumClient) context.Context {
	ctx, githubGrpcSpan := tracer.GrpcSpan(ctx, REQUEST_DEPLOYMENT_RPC_FUNC, REQUEST_DEPLOYMENT_RPC_FUNC, instrumentation.GITHUB_PROVIDER_SERVICE)
	defer githubGrpcSpan.End()

	ctxLogger := logger.NewFromContextOrDefault(ctx)
	response, err := services.SendGithubRpcRequest(ctx, body)
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		githubGrpcSpan.SetAttributes(attribute.Int("rpc.grpc.status_code", 500))
		githubGrpcSpan.RecordError(err)
		githubGrpcSpan.SetStatus(codes.Error, err.Error())
		ctxLogger.WithError(err).Error("github deployment dispatch failed")
	} else {
		g.JSON(http.StatusOK, gin.H{"response": string(response)})
		githubGrpcSpan.SetStatus(codes.Ok, GITHUB_END_OF_SPAN)
		ctxLogger.Info("github deployment dispatch succeeded")
	}

	return ctx
}

func sendGithubPRRpcRequestWithSpan(ctx context.Context, g *gin.Context, body []byte, tracer instrumentation.Traces, services calidum.CalidumClient) context.Context {
	ctx, githubGrpcSpan := tracer.GrpcSpan(ctx, FETCH_PR_RPC_FUNC, FETCH_PR_RPC_FUNC, instrumentation.GITHUB_PROVIDER_SERVICE)
	defer githubGrpcSpan.End()

	ctxLogger := logger.NewFromContextOrDefault(ctx)
	response, err := services.SendGithubPRRpcRequest(ctx, body)
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		githubGrpcSpan.SetAttributes(attribute.Int(grpcStatusCode, 500))
		githubGrpcSpan.RecordError(err)
		githubGrpcSpan.SetStatus(codes.Error, err.Error())
		ctxLogger.WithError(err).Error("github pull request fetch failed")
	} else {
		g.JSON(http.StatusOK, gin.H{"response": string(response)})
		githubGrpcSpan.SetStatus(codes.Ok, GITHUB_PR_END_OF_SPAN)
		ctxLogger.Info("github pull request fetch succeeded")
	}

	return ctx
}

func sendCedilleUserRpcRequestWithSpan(ctx context.Context, g *gin.Context, body []byte, tracer instrumentation.Traces, services calidum.CalidumClient) context.Context {
	ctx, githubGrpcSpan := tracer.GrpcSpan(ctx, ADD_CEDILLE_USER_RPC_FUNC, ADD_CEDILLE_USER_RPC_FUNC, instrumentation.GITHUB_PROVIDER_SERVICE)
	defer githubGrpcSpan.End()

	ctxLogger := logger.NewFromContextOrDefault(ctx)
	response, err := services.SendCedilleUserRpcRequest(ctx, body)
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		githubGrpcSpan.SetAttributes(attribute.Int("rpc.grpc.status_code", 500))
		githubGrpcSpan.RecordError(err)
		githubGrpcSpan.SetStatus(codes.Error, err.Error())
		ctxLogger.WithError(err).Error("cedille user workflow dispatch failed")
	} else {
		g.JSON(http.StatusOK, gin.H{"response": string(response)})
		githubGrpcSpan.SetStatus(codes.Ok, GITHUB_END_OF_SPAN)
		ctxLogger.Info("cedille user workflow dispatch succeeded")
	}

	return ctx
}

// emailPostRequest sends an email.
//
//	@Summary		Send an email
//	@Description	Sends an email through the email provider.
//	@Tags			email
//	@Accept			json
//	@Produce		json
//	@Param			request	body		server.MessageRequest	true	"Email details"
//	@Success		200		{string}	string					"OK"
//	@Failure		401		{object}	server.ErrorResponse	"Unauthorized"
//	@Failure		500		{object}	server.ErrorResponse	"Provider error"
//	@Security		ApiKeyAuth
//	@Router			/email [post]
func emailPostRequest(g *gin.Context, services calidum.CalidumClient, tracer instrumentation.Traces) {
	ctx := g.Request.Context()

	ctx, httpSpan := tracer.HttpPostSpan(ctx, g, EMAIL_POST_REQUEST)
	defer httpSpan.End()

	if !authenticationIsValid(g, httpSpan) {
		return
	}

	body, err := getRequestBody(g, httpSpan)
	if err != nil {
		return
	}

	sendEmailRpcRequestWithSpan(ctx, g, body, tracer, services)

	httpSpan.SetStatus(codes.Ok, OK_SPAN)
}

// discordPostRequest sends a Discord notification.
//
//	@Summary		Send a Discord notification
//	@Description	Sends a message to the configured Discord webhook.
//	@Tags			discord
//	@Accept			json
//	@Produce		json
//	@Param			request	body		server.MessageRequest	true	"Discord message details"
//	@Success		200		{string}	string					"OK"
//	@Failure		401		{object}	server.ErrorResponse	"Unauthorized"
//	@Failure		500		{object}	server.ErrorResponse	"Provider error"
//	@Security		ApiKeyAuth
//	@Router			/discord [post]
func discordPostRequest(g *gin.Context, services calidum.CalidumClient, tracer instrumentation.Traces) {
	ctx := g.Request.Context()

	ctx, httpSpan := tracer.HttpPostSpan(ctx, g, DISCORD_POST_REQUEST)
	defer httpSpan.End()

	if !authenticationIsValid(g, httpSpan) {
		return
	}

	body, err := getRequestBody(g, httpSpan)
	if err != nil {
		return
	}

	sendDiscordRpcRequestWithSpan(ctx, g, body, tracer, services)

	httpSpan.SetStatus(codes.Ok, OK_SPAN)
}

// shellPostRequest runs a command through the shell provider.
//
//	@Summary		Run a shell command
//	@Description	Sends a command to the shell provider and returns its output.
//	@Tags			shell
//	@Accept			json
//	@Produce		json
//	@Param			request	body		server.ShellCommandRequest	true	"Command to run"
//	@Success		200		{object}	server.Response				"Command output"
//	@Failure		401		{object}	server.ErrorResponse		"Unauthorized"
//	@Failure		500		{object}	server.ErrorResponse		"Provider error"
//	@Security		ApiKeyAuth
//	@Router			/command [post]
func shellPostRequest(g *gin.Context, services calidum.CalidumClient, tracer instrumentation.Traces) {
	ctx := g.Request.Context()

	ctx, httpSpan := tracer.HttpPostSpan(ctx, g, SHELL_POST_REQUEST)
	defer httpSpan.End()

	if !authenticationIsValid(g, httpSpan) {
		return
	}

	body, err := getRequestBody(g, httpSpan)
	if err != nil {
		return
	}

	sendShellRpcRequestWithSpan(ctx, g, body, tracer, services)

	httpSpan.SetStatus(codes.Ok, OK_SPAN)
}

// clusterPostRequest returns the Kubernetes deployments of a club.
//
//	@Summary		Get club deployments
//	@Description	Returns the Kubernetes deployment status for a club as a JSON-encoded string.
//	@Tags			cluster
//	@Accept			json
//	@Produce		json
//	@Param			request	body		server.ClusterRequest	true	"Club to query"
//	@Success		200		{object}	server.Response			"Deployment data"
//	@Failure		401		{object}	server.ErrorResponse	"Unauthorized"
//	@Failure		500		{object}	server.ErrorResponse	"Cluster provider error"
//	@Security		ApiKeyAuth
//	@Router			/cluster [post]
func clusterPostRequest(g *gin.Context, services calidum.CalidumClient, tracer instrumentation.Traces) {
	ctx := g.Request.Context()

	ctx, httpSpan := tracer.HttpPostSpan(ctx, g, CLUSTER_POST_REQUEST)
	defer httpSpan.End()

	if !authenticationIsValid(g, httpSpan) {
		return
	}

	body, err := getRequestBody(g, httpSpan)
	if err != nil {
		return
	}

	sendClusterRpcRequestWithSpan(ctx, g, body, tracer, services)

	httpSpan.SetStatus(codes.Ok, OK_SPAN)
}

// githubPostRequest triggers a deployment workflow.
//
//	@Summary		Trigger a deployment workflow
//	@Description	Dispatches a deployment workflow in the k8s-shared repository.
//	@Tags			github
//	@Accept			json
//	@Produce		json
//	@Param			request	body		server.GithubDeploymentRequest	true	"Deployment details"
//	@Success		200		{object}	server.Response					"Workflow run URL"
//	@Failure		401		{object}	server.ErrorResponse			"Unauthorized"
//	@Failure		500		{object}	server.ErrorResponse			"Github provider error"
//	@Security		ApiKeyAuth
//	@Router			/github [post]
func githubPostRequest(g *gin.Context, services calidum.CalidumClient, tracer instrumentation.Traces) {
	ctx := g.Request.Context()

	ctx, httpSpan := tracer.HttpPostSpan(ctx, g, GITHUB_POST_REQUEST)
	defer httpSpan.End()

	if !authenticationIsValid(g, httpSpan) {
		return
	}

	body, err := getRequestBody(g, httpSpan)
	if err != nil {
		return
	}

	sendGithubRpcRequestWithSpan(ctx, g, body, tracer, services)

	httpSpan.SetStatus(codes.Ok, OK_SPAN)
}

// githubUserPostRequest adds a user to Cedille.
//
//	@Summary		Add a Cedille user
//	@Description	Dispatches the add-new-member workflow for a Cedille user.
//	@Tags			github
//	@Accept			json
//	@Produce		json
//	@Param			request	body		server.CedilleUserRequest	true	"User details"
//	@Success		200		{object}	server.Response				"Workflow run URL"
//	@Failure		401		{object}	server.ErrorResponse		"Unauthorized"
//	@Failure		500		{object}	server.ErrorResponse		"Github provider error"
//	@Security		ApiKeyAuth
//	@Router			/github/user [post]
func githubUserPostRequest(g *gin.Context, services calidum.CalidumClient, tracer instrumentation.Traces) {
	ctx := g.Request.Context()

	ctx, httpSpan := tracer.HttpPostSpan(ctx, g, GITHUB_USER_POST_REQUEST)
	defer httpSpan.End()

	if !authenticationIsValid(g, httpSpan) {
		return
	}

	body, err := getRequestBody(g, httpSpan)
	if err != nil {
		return
	}

	sendCedilleUserRpcRequestWithSpan(ctx, g, body, tracer, services)

	httpSpan.SetStatus(codes.Ok, OK_SPAN)
}

// githubPRPostRequest returns the pull requests of a club.
//
//	@Summary		Get club pull requests
//	@Description	Returns the k8s-shared pull requests labelled for a club as a JSON-encoded string.
//	@Tags			github
//	@Accept			json
//	@Produce		json
//	@Param			request	body		server.FetchPRRequest	true	"Club to query"
//	@Success		200		{object}	server.Response			"Pull request data"
//	@Failure		401		{object}	server.ErrorResponse	"Unauthorized"
//	@Failure		500		{object}	server.ErrorResponse	"Github provider error"
//	@Security		ApiKeyAuth
//	@Router			/github/prs [post]
func githubPRPostRequest(g *gin.Context, services calidum.CalidumClient, tracer instrumentation.Traces) {
	ctx := g.Request.Context()

	ctx, httpSpan := tracer.HttpPostSpan(ctx, g, GITHUB_PR_POST_REQUEST)
	defer httpSpan.End()

	if !authenticationIsValid(g, httpSpan) {
		return
	}

	body, err := getRequestBody(g, httpSpan)
	if err != nil {
		return
	}

	sendGithubPRRpcRequestWithSpan(ctx, g, body, tracer, services)

	httpSpan.SetStatus(codes.Ok, OK_SPAN)
}

// defaultPostRequest sends an email and a Discord message.
//
//	@Summary		Send an email and a Discord notification
//	@Description	Sends the same message through both the email and Discord providers.
//	@Tags			notifications
//	@Accept			json
//	@Produce		json
//	@Param			request	body		server.MessageRequest	true	"Notification details"
//	@Success		200		{string}	string					"OK"
//	@Failure		401		{object}	server.ErrorResponse	"Unauthorized"
//	@Failure		500		{object}	server.ErrorResponse	"Provider error"
//	@Security		ApiKeyAuth
//	@Router			/ [post]
func defaultPostRequest(g *gin.Context, services calidum.CalidumClient, tracer instrumentation.Traces) {
	ctx := g.Request.Context()

	ctx, httpSpan := tracer.HttpPostSpan(ctx, g, DEFAULT_POST_REQUEST)
	defer httpSpan.End()

	if !authenticationIsValid(g, httpSpan) {
		return
	}

	body, err := getRequestBody(g, httpSpan)
	if err != nil {
		return
	}

	sendDiscordRpcRequestWithSpan(ctx, g, body, tracer, services)

	sendEmailRpcRequestWithSpan(ctx, g, body, tracer, services)

	httpSpan.SetStatus(codes.Ok, OK_SPAN)

}
