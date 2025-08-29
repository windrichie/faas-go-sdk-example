package main

import (
	"fmt"
	"strings"

	"github.com/volcengine/volcengine-go-sdk/service/vefaas"
	"github.com/volcengine/volcengine-go-sdk/volcengine"
	"github.com/volcengine/volcengine-go-sdk/volcengine/credentials"
	"github.com/volcengine/volcengine-go-sdk/volcengine/session"
)

// Config holds the VE FaaS configuration
type Config struct {
	Region          string
	AccessKey       string
	SecretKey       string
	VpcId           string
	SubnetId        string
	SecurityGroupId string
}

// getConfig returns the configuration with credentials and VPC settings
func getConfig() *Config {
	return &Config{
		// Replace with your actual credentials and settings
		Region:          "ap-southeast-1",
		AccessKey:       "your-access-key", // Replace with your actual access key
		SecretKey:       "your-secret-key", // Replace with your actual secret key
		VpcId:           "vpc-xxxxx",       // Replace with your VPC ID
		SubnetId:        "subnet-xxxxx",    // Replace with your subnet ID
		SecurityGroupId: "sg-xxxxx",        // Replace with your security group ID
	}
}

// createVEFaaSClient creates and returns a VE FaaS client using the provided config
func createVEFaaSClient(config *Config) interface{} {
	// Create configuration with credentials
	volcConfig := volcengine.NewConfig().
		WithCredentials(credentials.NewStaticCredentials(config.AccessKey, config.SecretKey, "")).
		WithRegion(config.Region)

	// Create session
	s, err := session.NewSession(volcConfig)
	if err != nil {
		panic(fmt.Sprintf("Failed to create session: %v", err))
	}

	// Create and return VE FaaS client
	return vefaas.New(s)
}

func main() {
	fmt.Println("=== VE FaaS SDK Examples ===")
	fmt.Println()

	// Get configuration
	config := getConfig()

	// Create VE FaaS client
	client := createVEFaaSClient(config)

	// Example 1: Create function with container image
	// You will first need to precache the container image, this is one time activity for
	fmt.Println("Precache Sandbox Image")
	customImageURL := "zzq-cr01-ap-southeast-1.cr.bytepluses.com/win-test-namespace/dummy-microservices:latest" // Replace with your image URL
	PrecacheSandboxImage(client, config, customImageURL)
	fmt.Println("Running Example 1: Create Function with Container Image")
	imageParams := ImageFunctionParams{
		FunctionName:   "test-sdk-function",
		ImageURL:       "zzq-cr01-ap-southeast-1.cr.bytepluses.com/win-test-namespace/dummy-microservices:latest", // Replace with your image URL
		Command:        "python -u train_simulation.py",
		InstanceType:   "nvidia-tesla-l20",
		RequestTimeout: 120,
		ExclusiveMode:  true,
		EnableTLS:      true,
		TLSProjectId:   "348d7158-d3d5-4391-a5b6-dd37269efbf7", // Replace with your TLS project ID
		TLSTopicId:     "08cdd309-62e5-4003-8880-da8bc908465c", // Replace with your TLS topic ID
		EnableTOS:      true,
		TOSBucketName:  "win-test-bucket",
		TOSBucketPath:  "/",
		TOSEndpoint:    "http://tos-ap-southeast-1.ibytepluses.com",
		TOSMountPath:   "/mnt/tos",
		TOSAccessKey:   "your-access-key", // Replace with your TOS access key
		TOSSecretKey:   "your-secret-key", // Replace with your TOS secret key
	}
	CreateFunctionWithContainerImage(client, config, imageParams)

	// Example 2: List all functions
	// fmt.Println("Running Example 2: List All Functions")
	// ListFunctions(client, config)

	// Example 3: List functions by IDs (filter by specific function IDs)
	fmt.Println("Running Example 3: List Functions by IDs")
	functionIds := []string{"z54v7fei"} // Replace with actual function IDs
	ListFunctionsByIds(client, config, functionIds)

	fmt.Println("\n=== Run completed ===")
}

// ImageFunctionParams holds parameters for creating image-based functions
type ImageFunctionParams struct {
	FunctionName   string
	ImageURL       string
	Command        string
	InstanceType   string
	RequestTimeout int32
	ExclusiveMode  bool
	EnableTLS      bool
	TLSProjectId   string
	TLSTopicId     string
	EnableTOS      bool
	TOSBucketName  string
	TOSBucketPath  string
	TOSEndpoint    string
	TOSMountPath   string
	TOSAccessKey   string
	TOSSecretKey   string
}

// CreateFunctionWithContainerImage creates a microservice function using container image deployment with advanced features
func CreateFunctionWithContainerImage(client interface{}, config *Config, params ImageFunctionParams) {
	// Create function with container image configuration
	vefaasClient := client.(interface {
		CreateFunction(*vefaas.CreateFunctionInput) (*vefaas.CreateFunctionOutput, error)
	})

	// Prepare TLS config if enabled
	var tlsConfig *vefaas.TlsConfigForCreateFunctionInput
	if params.EnableTLS {
		tlsConfig = &vefaas.TlsConfigForCreateFunctionInput{
			EnableLog:    volcengine.Bool(true),
			TlsProjectId: volcengine.String(params.TLSProjectId),
			TlsTopicId:   volcengine.String(params.TLSTopicId),
		}
	}

	// Prepare TOS mount config if enabled
	var tosMountConfig *vefaas.TosMountConfigForCreateFunctionInput
	if params.EnableTOS {
		credentials := &vefaas.CredentialsForCreateFunctionInput{
			AccessKeyId:     volcengine.String(params.TOSAccessKey),
			SecretAccessKey: volcengine.String(params.TOSSecretKey),
		}

		mountPoint := &vefaas.MountPointForCreateFunctionInput{
			BucketName:     volcengine.String(params.TOSBucketName),
			BucketPath:     volcengine.String(params.TOSBucketPath),
			Endpoint:       volcengine.String(params.TOSEndpoint),
			LocalMountPath: volcengine.String(params.TOSMountPath),
		}

		tosMountConfig = &vefaas.TosMountConfigForCreateFunctionInput{
			Credentials: credentials,
			EnableTos:   volcengine.Bool(true),
			MountPoints: []*vefaas.MountPointForCreateFunctionInput{mountPoint},
		}
	}

	// Create function input with all configurations
	createInput := &vefaas.CreateFunctionInput{
		Name:           volcengine.String(params.FunctionName),
		Runtime:        volcengine.String("native/v1"), // Microservices only support native/v1
		SourceType:     volcengine.String("image"),     // Specify image deployment
		Source:         volcengine.String(params.ImageURL),
		Command:        volcengine.String(params.Command),
		InstanceType:   volcengine.String(params.InstanceType),
		RequestTimeout: volcengine.Int32(params.RequestTimeout),
		ExclusiveMode:  volcengine.Bool(params.ExclusiveMode),
		VpcConfig: &vefaas.VpcConfigForCreateFunctionInput{
			EnableVpc: volcengine.Bool(false),
		},
		CpuStrategy: volcengine.String("always"), // Microservices default to always allocate CPU
	}

	// Add optional configurations
	if tlsConfig != nil {
		createInput.TlsConfig = tlsConfig
	}
	if tosMountConfig != nil {
		createInput.TosMountConfig = tosMountConfig
	}

	resp, err := vefaasClient.CreateFunction(createInput)

	if err != nil {
		panic(fmt.Sprintf("Failed to create function with image: %v", err))
	}

	fmt.Println("Function with container image created successfully!")
	fmt.Printf("Response: %+v\n", resp)
}

// ListFunctions demonstrates how to list all functions in your VE FaaS account
func ListFunctions(client interface{}, config *Config) {
	// List functions with basic pagination
	vefaasClient := client.(interface {
		ListFunctions(*vefaas.ListFunctionsInput) (*vefaas.ListFunctionsOutput, error)
	})
	resp, err := vefaasClient.ListFunctions(&vefaas.ListFunctionsInput{
		// Add parameters here based on actual API documentation
		// Example: Add pagination
		// PageNumber: volcengine.Int32(1),
		// PageSize:   volcengine.Int32(20),
	})

	if err != nil {
		panic(fmt.Sprintf("Failed to list functions: %v", err))
	}

	// Display results
	fmt.Println("=== VE FaaS Functions List ===")

	if resp != nil {
		fmt.Printf("Response received successfully\n")
		fmt.Printf("Response details: %+v\n", resp)
	} else {
		fmt.Println("No response received.")
	}
}

// PrecacheSandboxImage precaches a container image for use in VE FaaS functions
func PrecacheSandboxImage(client interface{}, config *Config, imageURL string) {
	// Precache sandbox image
	vefaasClient := client.(interface {
		PrecacheSandboxImages(*vefaas.PrecacheSandboxImagesInput) (*vefaas.PrecacheSandboxImagesOutput, error)
	})

	resp, err := vefaasClient.PrecacheSandboxImages(&vefaas.PrecacheSandboxImagesInput{
		ImageUrls: []*string{volcengine.String(imageURL)},
	})

	if err != nil {
		// Check if the error is because the image is already precached
		errorMsg := err.Error()
		if strings.Contains(errorMsg, "sandbox image url already exist") {
			fmt.Printf("=== Sandbox Image Already Precached ===\n")
			fmt.Printf("Image URL: %s\n", imageURL)
			fmt.Println("The image is already precached and ready to use.")
			return
		}
		// For other errors, still panic
		panic(fmt.Sprintf("Failed to precache sandbox image: %v", err))
	}

	fmt.Printf("=== Sandbox Image Precaching Started ===\n")
	fmt.Printf("Image URL: %s\n", imageURL)
	fmt.Printf("Response: %+v\n", resp)
	fmt.Println("Note: Precaching may take several minutes to complete.")
	fmt.Println("You can check the status using GetImageSyncStatus API.")
}

// ListFunctionsByIds demonstrates how to list functions filtered by function IDs
func ListFunctionsByIds(client interface{}, config *Config, functionIds []string) {
	// List functions with ID filter
	vefaasClient := client.(interface {
		ListFunctions(*vefaas.ListFunctionsInput) (*vefaas.ListFunctionsOutput, error)
	})

	// Create filter for function IDs
	reqFilters := &vefaas.FilterForListFunctionsInput{
		Name:   volcengine.String("Ids"),
		Values: volcengine.StringSlice(functionIds),
	}

	resp, err := vefaasClient.ListFunctions(&vefaas.ListFunctionsInput{
		Filters: []*vefaas.FilterForListFunctionsInput{reqFilters},
	})

	if err != nil {
		panic(fmt.Sprintf("Failed to list functions by IDs: %v", err))
	}

	// Display results
	fmt.Printf("=== VE FaaS Functions Filtered by IDs: %v ===\n", functionIds)

	if resp != nil {
		fmt.Printf("Response received successfully\n")
		fmt.Printf("Response details: %+v\n", resp)
	} else {
		fmt.Println("No response received.")
	}
}
