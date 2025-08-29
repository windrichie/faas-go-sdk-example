# VE FaaS SDK Go Example

This project demonstrates how to use the VolcEngine (VE) FaaS Go SDK to create and manage serverless functions with container images.

## Prerequisites

- Go 1.14+ installed
- BytePlus/VE account with FaaS service access
- Valid Access Key and Secret Key
- VPC, Subnet, and Security Group configured
- Container image in Container Registry

## Quick Start

### 1. Setup Project

```bash
go mod init ve-faas-sdk-example
go get -u github.com/volcengine/volcengine-go-sdk
go mod tidy
```

### 2. Configure Credentials

Update the `getConfig()` function in `main.go`:

```go
func getConfig() *Config {
    return &Config{
        Region:          "ap-southeast-1",        // Your region
        AccessKey:       "your-access-key",      // Your access key
        SecretKey:       "your-secret-key",      // Your secret key
        VpcId:           "vpc-xxxxx",            // Your VPC ID
        SubnetId:        "subnet-xxxxx",         // Your subnet ID
        SecurityGroupId: "sg-xxxxx",             // Your security group ID
    }
}
```

### 3. Run Examples

```bash
go run main.go
```

## Available Functions

### 1. Precache Container Image

Precaches your container image for VE FaaS (required before creating functions):

```go
PrecacheSandboxImage(client, config, imageURL)
```

### 2. Create Function with Container Image

Creates a microservice function using container image deployment:

```go
CreateFunctionWithContainerImage(client, config, imageParams)
```

**Key Features:**
- GPU instance support (`nvidia-tesla-l20`)
- TLS logging integration
- TOS (Object Storage) mounting
- Custom execution commands
- VPC configuration

### 3. List Functions

List all functions or filter by specific function IDs:

```go
// List all functions
ListFunctions(client, config)

// List specific functions by ID
ListFunctionsByIds(client, config, functionIds)
```

## Configuration Parameters

### ImageFunctionParams

| Parameter | Description | Example |
|-----------|-------------|----------|
| `FunctionName` | Function name | `"test-sdk-function"` |
| `ImageURL` | Container image URL | `"registry.com/namespace/image:tag"` |
| `Command` | Execution command | `"python -u train_simulation.py"` |
| `InstanceType` | Instance type | `"nvidia-tesla-l20"` |
| `RequestTimeout` | Timeout in seconds | `120` |
| `EnableTLS` | Enable TLS logging | `true` |
| `TLSProjectId` | TLS project ID | `"48f49d74-cd50-4591-a3d0-****"` |
| `TLSTopicId` | TLS topic ID | `"0cd4e4c4-5436-4b05-b39e-****"` |
| `EnableTOS` | Enable TOS mounting | `true` |
| `TOSBucketName` | TOS bucket name | `"my-bucket"` |

## Workflow

1. **Precache Image**: Run `PrecacheSandboxImage()` to precache your container image
2. **Create Function**: Use `CreateFunctionWithContainerImage()` with your parameters
3. **List Functions**: Use `ListFunctions()` or `ListFunctionsByIds()` to verify

## Error Handling

- **Already Precached**: Gracefully handles "image already exists" errors
- **Missing Parameters**: Clear error messages for required TLS/TOS parameters
- **VPC Issues**: Validates VPC configuration

## Security Notes

⚠️ **Never commit credentials to version control**

Use environment variables:

```bash
export VE_ACCESS_KEY="your-access-key"
export VE_SECRET_KEY="your-secret-key"
```

## References

- [VE FaaS Documentation](https://www.volcengine.com/docs/6662/1386372)
- [VolcEngine Go SDK](https://github.com/volcengine/volcengine-go-sdk)
- [VE FaaS API Reference](https://api.volcengine.com/api-sdk/view?serviceCode=vefaas&version=2024-06-06&language=Golang)
