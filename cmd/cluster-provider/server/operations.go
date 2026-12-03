package server

import (
	"context"
	"encoding/json"
	"fmt"

	cluster_provider "github.com/clubcedille/calidum-rotae-backend/pkg/proto-gen/cluster-provider"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

const (
	CLUB_LABEL = "k8s.cedille.club/club"
)

type Deployment struct {
	Name                string `json:"name"`
	AvailableReplicas   int32  `json:"availableReplicas"`
	UnavailableReplicas int32  `json:"unavailableReplicas"`
}
type Server struct {
	cluster_provider.ClusterProviderServer
	dev        bool
	kubeconfig string
}

func NewServer(dev bool, kubeconfig string) *Server {
	return &Server{
		dev:        dev,
		kubeconfig: kubeconfig,
	}
}

// ConnectCluster builds a Kubernetes clientset from the in-cluster config, or
// from a local kubeconfig when the server runs in dev mode.
func (server *Server) ConnectCluster() (*kubernetes.Clientset, error) {
	config, err := server.restConfig()
	if err != nil {
		return nil, fmt.Errorf("error building cluster config: %w", err)
	}

	// Configure client-side rate limiting.
	config.QPS = 50
	config.Burst = 100

	// A clientset contains clients for all the API groups and versions supported
	// by the cluster.
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("error creating kubernetes client: %w", err)
	}

	return clientset, nil
}

func (server *Server) restConfig() (*rest.Config, error) {
	// Passing --kubeconfig implies dev mode, even without --dev.
	if !server.dev && server.kubeconfig == "" {
		return rest.InClusterConfig()
	}

	// This respects $KUBECONFIG and ~/.kube/config by default, and uses the
	// provided path when one is set.
	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
	if server.kubeconfig != "" {
		loadingRules.ExplicitPath = server.kubeconfig
	}

	return clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		loadingRules,
		&clientcmd.ConfigOverrides{},
	).ClientConfig()
}

func (server *Server) GetDeployments(ctx context.Context, message *cluster_provider.DeploymentRequest) (*cluster_provider.GetDeploymentsResponse, error) {
	club := message.GetClub()
	resp := ""

	clientset, err := server.ConnectCluster()
	if err != nil {
		return &cluster_provider.GetDeploymentsResponse{}, fmt.Errorf("Error encountered: %s", err)
	}

	// Use the clientset to interact with the API.
	opts := metav1.ListOptions{
		LabelSelector: fmt.Sprintf("%s=%s", CLUB_LABEL, club),
	}

	// pods, err := clientset.CoreV1().Pods(metav1.NamespaceAll).List(ctx, opts)
	deployments, err := clientset.AppsV1().Deployments(metav1.NamespaceAll).List(ctx, opts)
	if err != nil {
		return &cluster_provider.GetDeploymentsResponse{}, fmt.Errorf("Error encountered: %s", err)
	}

	items := make([]Deployment, 0, len(deployments.Items))
	for _, d := range deployments.Items {
		items = append(items,
			Deployment{
				AvailableReplicas:   d.Status.AvailableReplicas,
				UnavailableReplicas: d.Status.UnavailableReplicas,
				Name:                d.Name,
			})
	}

	respBytes, err := json.Marshal(items)
	if err != nil {
		return &cluster_provider.GetDeploymentsResponse{}, fmt.Errorf("error encoding deployments: %w", err)
	}

	resp = string(respBytes)
	return &cluster_provider.GetDeploymentsResponse{ResourcesResponse: resp}, nil
}
