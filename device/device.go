package device

import (
	"context"

	"cloud.google.com/go/compute/metadata"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	awsiot "github.com/aws/aws-sdk-go-v2/service/iot"
	"github.com/aws/aws-sdk-go-v2/service/iot/types"
	fedident "github.com/mtraver/environmental-sensor/federatedidentity"
)

// GetDevicesAWS gets all devices (called "things" in AWS IoT Core).
func GetDevicesAWS(ctx context.Context, roleARN, region string) ([]types.ThingAttribute, error) {
	var cfg aws.Config

	// If we're on GCE, assume AWS role and fetch credentials.
	if metadata.OnGCE() {
		creds, err := fedident.GetCredentialsForRole(ctx, roleARN, region)
		if err != nil {
			return nil, err
		}

		cfg, err = config.LoadDefaultConfig(
			ctx, config.WithRegion(region), config.WithCredentialsProvider(creds))
		if err != nil {
			return nil, err
		}
	} else {
		var err error
		cfg, err = config.LoadDefaultConfig(ctx, config.WithRegion(region))
		if err != nil {
			return nil, err
		}
	}

	return listThings(ctx, awsiot.NewFromConfig(cfg))
}

// listThings fetches all AWS IOT Core "things".
func listThings(ctx context.Context, client awsiot.ListThingsAPIClient) ([]types.ThingAttribute, error) {
	var things []types.ThingAttribute

	paginator := awsiot.NewListThingsPaginator(client, &awsiot.ListThingsInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		things = append(things, page.Things...)
	}

	return things, nil
}

// GetDeviceIDsAWS gets the IDs of all devices (called "things" in AWS IoT Core).
func GetDeviceIDsAWS(ctx context.Context, roleARN, region string) ([]string, error) {
	things, err := GetDevicesAWS(ctx, roleARN, region)
	if err != nil {
		return []string{}, err
	}

	ids := make([]string, len(things))
	for i, t := range things {
		ids[i] = aws.ToString(t.ThingName)
	}

	return ids, nil
}
