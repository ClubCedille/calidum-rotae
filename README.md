# calidum-rotae-backend

[![Argo CD status](https://argocd.etsmtl.club/api/badge?name=calidum-rotae-shared&showAppName=true)](https://argocd.etsmtl.club/applications/calidum-rotae-shared)

Backend for Calidum Rotae

## Architecture back-end gRPC

![calidum-rotae](docs/architecture.png)

## API documentation

The generated Swagger UI for the `calidum-rotae-service` HTTP gateway is served at
`http://localhost:3005/swagger/index.html` when the service is running.

Regenerate the OpenAPI spec after changing an HTTP route with:

```bash
make docs
```

## Contributing

For the in-depth contributing guide, head over to [CONTRIBUTING.md](./CONTRIBUTING.md).