package client

import (
	"context"
	"fmt"
	"os"

	"github.com/clubcedille/calidum-rotae-backend/cmd/calidum-rotae-service/config"
	cluster_provider "github.com/clubcedille/calidum-rotae-backend/pkg/proto-gen/cluster-provider"
	discord_provider "github.com/clubcedille/calidum-rotae-backend/pkg/proto-gen/discord-provider"
	email_provider "github.com/clubcedille/calidum-rotae-backend/pkg/proto-gen/email-provider"
	github_provider "github.com/clubcedille/calidum-rotae-backend/pkg/proto-gen/github-provider"
	shell_provider "github.com/clubcedille/calidum-rotae-backend/pkg/proto-gen/shell-provider"
	"github.com/spf13/viper"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	ENV_CERTIFICATE_FILE_PATH = "CERTIFICATE_FILE_PATH"
)

func InitFromViper(ctx context.Context, v *viper.Viper) (
	discordClient discord_provider.DiscordProviderClient,
	emailClient email_provider.EmailProviderClient,
	shellClient shell_provider.ShellProviderClient,
	clusterClient cluster_provider.ClusterProviderClient,
	githubClient github_provider.GithubProviderClient,
	err error,
) {

	certFilePath := os.Getenv(ENV_CERTIFICATE_FILE_PATH)

	discordClient, err = initDiscordProviderClient(ctx, v, certFilePath)
	if err != nil {
		err = fmt.Errorf("error when initializing discord provider client: %s", err)
		return
	}

	emailClient, err = initEmailProviderClient(ctx, v, certFilePath)
	if err != nil {
		err = fmt.Errorf("error when initializing email provider client: %s", err)
		return
	}

	shellClient, err = initShellProviderClient(ctx, v, certFilePath)
	if err != nil {
		err = fmt.Errorf("error when initializing shell provider client: %s", err)
		return
	}

	clusterClient, err = initClusterProviderClient(ctx, v, certFilePath)
	if err != nil {
		err = fmt.Errorf("error when initializing cluster provider client: %s", err)
		return
	}

	githubClient, err = initGithubProviderClient(ctx, v, certFilePath)
	if err != nil {
		err = fmt.Errorf("error when initializing github provider client: %s", err)
		return
	}

	return
}

func initDiscordProviderClient(ctx context.Context, v *viper.Viper, certFilePath string) (client discord_provider.DiscordProviderClient, err error) {
	hostname := v.GetString(config.FlagDiscordProviderHostname)
	port := v.GetUint32(config.FlagDiscordProviderPort)
	target := fmt.Sprintf("%s:%d", hostname, port)

	conn := &grpc.ClientConn{}
	var creds credentials.TransportCredentials
	if certFilePath != "" {
		creds, err = credentials.NewClientTLSFromFile(certFilePath, "")

	} else {
		creds = insecure.NewCredentials()
	}

	conn, err = grpc.NewClient(target, grpc.WithTransportCredentials(creds))
	if err != nil {
		return nil, fmt.Errorf("error when dialing github microservice: %s", err)
	}

	return discord_provider.NewDiscordProviderClient(conn), nil
}

func initEmailProviderClient(ctx context.Context, v *viper.Viper, certFilePath string) (client email_provider.EmailProviderClient, err error) {
	hostname := v.GetString(config.FlagEmailProviderHostname)
	port := v.GetUint32(config.FlagEmailProviderPort)
	target := fmt.Sprintf("%s:%d", hostname, port)

	conn := &grpc.ClientConn{}
	var creds credentials.TransportCredentials
	if certFilePath != "" {
		creds, err = credentials.NewClientTLSFromFile(certFilePath, "")

	} else {
		creds = insecure.NewCredentials()
	}

	conn, err = grpc.NewClient(target, grpc.WithTransportCredentials(creds))
	if err != nil {
		return nil, fmt.Errorf("error when dialing github microservice: %s", err)
	}

	return email_provider.NewEmailProviderClient(conn), nil
}

func initShellProviderClient(ctx context.Context, v *viper.Viper, certFilePath string) (client shell_provider.ShellProviderClient, err error) {
	hostname := v.GetString(config.FlagShellProviderHostname)
	port := v.GetUint32(config.FlagShellProviderPort)
	target := fmt.Sprintf("%s:%d", hostname, port)

	conn := &grpc.ClientConn{}
	var creds credentials.TransportCredentials
	if certFilePath != "" {
		creds, err = credentials.NewClientTLSFromFile(certFilePath, "")

	} else {
		creds = insecure.NewCredentials()
	}

	conn, err = grpc.NewClient(target, grpc.WithTransportCredentials(creds))
	if err != nil {
		return nil, fmt.Errorf("error when dialing github microservice: %s", err)
	}

	return shell_provider.NewShellProviderClient(conn), nil
}

func initClusterProviderClient(ctx context.Context, v *viper.Viper, certFilePath string) (client cluster_provider.ClusterProviderClient, err error) {
	hostname := v.GetString(config.FlagClusterProviderHostname)
	port := v.GetUint32(config.FlagClusterProviderPort)
	target := fmt.Sprintf("%s:%d", hostname, port)

	conn := &grpc.ClientConn{}
	var creds credentials.TransportCredentials
	if certFilePath != "" {
		creds, err = credentials.NewClientTLSFromFile(certFilePath, "")

	} else {
		creds = insecure.NewCredentials()
	}

	conn, err = grpc.NewClient(target, grpc.WithTransportCredentials(creds))
	if err != nil {
		return nil, fmt.Errorf("error when dialing github microservice: %s", err)
	}

	return cluster_provider.NewClusterProviderClient(conn), nil
}

func initGithubProviderClient(ctx context.Context, v *viper.Viper, certFilePath string) (client github_provider.GithubProviderClient, err error) {
	hostname := v.GetString(config.FlagGithubProviderHostname)
	port := v.GetUint32(config.FlagGithubProviderPort)
	target := fmt.Sprintf("%s:%d", hostname, port)

	conn := &grpc.ClientConn{}
	var creds credentials.TransportCredentials
	if certFilePath != "" {
		creds, err = credentials.NewClientTLSFromFile(certFilePath, "")

	} else {
		creds = insecure.NewCredentials()
	}

	conn, err = grpc.NewClient(target, grpc.WithTransportCredentials(creds))
	if err != nil {
		return nil, fmt.Errorf("error when dialing github microservice: %s", err)
	}


	return github_provider.NewGithubProviderClient(conn), nil
}
