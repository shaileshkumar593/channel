Running the Application in Different Environments
With .env file:
Windows:
CMD:
set GO_ENV=prod
go run main.go

set GO_ENV=test
go run main.go

Powershell:
$env:GO_ENV = "prod"
go run main.go

$env:GO_ENV = "test"
go run main.go

Linux:
GO_ENV=prod go run main.go
GO_ENV=test go run main.go

DOCKER:
Production:
docker run -e GO_ENV=prod my-go-app
Test:
docker run -e GO_ENV=test my-go-app

Kubernetes:
Modify the GO_ENV value in the YAML file in following block to "test" or "prod".
# Environment flag to determine the environment
- name: GO_ENV
value: "prod"