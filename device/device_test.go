package device

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsiot "github.com/aws/aws-sdk-go-v2/service/iot"
	"github.com/aws/aws-sdk-go-v2/service/iot/types"
	"github.com/google/go-cmp/cmp"
)

// fakeLister serves pages keyed by the token that requests them.
type fakeLister map[string]*awsiot.ListThingsOutput

func (f fakeLister) ListThings(_ context.Context, in *awsiot.ListThingsInput, _ ...func(*awsiot.Options)) (*awsiot.ListThingsOutput, error) {
	return f[aws.ToString(in.NextToken)], nil
}

func TestListThings(t *testing.T) {
	client := fakeLister{
		"": {
			Things:    []types.ThingAttribute{{ThingName: aws.String("a")}},
			NextToken: aws.String("page2"),
		},
		"page2": {
			Things: []types.ThingAttribute{{ThingName: aws.String("b")}},
		},
	}

	things, err := listThings(context.Background(), client)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got []string
	for _, thing := range things {
		got = append(got, aws.ToString(thing.ThingName))
	}
	if diff := cmp.Diff([]string{"a", "b"}, got); diff != "" {
		t.Errorf("unexpected things (-want +got):\n%s", diff)
	}
}
