package server

// Requester is the person or service requesting an action.
type Requester struct {
	FirstName string `json:"firstName" example:"Alexandre"`
	LastName  string `json:"lastName" example:"Baudouin-Vegas"`
	Email     string `json:"email" example:"alex@cedille.club"`
}

// MessageRequest is the body accepted by the notification endpoints.
type MessageRequest struct {
	Sender         Requester `json:"sender"`
	RequestService string    `json:"requestService" example:"calidum-rotae"`
	RequestDetails string    `json:"requestDetails" example:"A new club requested a deployment."`
}

// ShellCommandRequest is the body accepted by the command endpoint.
type ShellCommandRequest struct {
	RequestCommand string `json:"requestCommand" example:"echo hello"`
}

// ClusterRequest is the body accepted by the cluster endpoint.
type ClusterRequest struct {
	Club string `json:"club" example:"integrale"`
}

// GithubDeploymentRequest is the body accepted by the deployment endpoint.
type GithubDeploymentRequest struct {
	ClubName string `json:"clubName" example:"integrale"`
	Domain   string `json:"domain" example:"integrale.etsmtl.club"`
	Workflow string `json:"workflow" example:"outline"`
	UserUID  string `json:"userUID" example:"2"`
}

// FetchPRRequest is the body accepted by the pull request endpoint.
type FetchPRRequest struct {
	Club string `json:"club" example:"integrale"`
}

// CedilleUserRequest is the body accepted by the Cedille user endpoint.
type CedilleUserRequest struct {
	GithubUsername string `json:"githubUsername" example:"alexvegas22"`
	GithubEmail    string `json:"githubEmail" example:"alex@cedille.club"`
	ClusterRole    string `json:"clusterRole" example:"Reader"`
	NetdataRole    string `json:"netdataRole" example:"observer"`
	TeamSre        bool   `json:"teamSre" example:"false"`
	UserUID        string `json:"userUID" example:"2"`
}

// Response is the standard success envelope. Some endpoints return an empty body.
type Response struct {
	Response string `json:"response"`
}

// ErrorResponse is returned when a request fails.
type ErrorResponse struct {
	Error string `json:"error"`
}
