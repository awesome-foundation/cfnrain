package cfn_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/cloudformation/types"
	"github.com/awesome-foundation/cfnrain/internal/aws/cfn"
)

func TestCreateStackSetInstancesPassesCallAsWhenWaiting(t *testing.T) {
	var describeCallAs string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/xml")
		switch r.Form.Get("Action") {
		case "CreateStackInstances":
			fmt.Fprint(w, "<CreateStackInstancesResponse><CreateStackInstancesResult><OperationId>op-123</OperationId></CreateStackInstancesResult></CreateStackInstancesResponse>")
		case "DescribeStackSetOperation":
			describeCallAs = r.Form.Get("CallAs")
			if describeCallAs != string(types.CallAsDelegatedAdmin) {
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprint(w, "<ErrorResponse><Error><Type>Sender</Type><Code>StackSetNotFoundException</Code><Message>StackSet test-stackset not found</Message></Error></ErrorResponse>")
				return
			}
			fmt.Fprint(w, "<DescribeStackSetOperationResponse><DescribeStackSetOperationResult><StackSetOperation><OperationId>op-123</OperationId><Status>SUCCEEDED</Status></StackSetOperation></DescribeStackSetOperationResult></DescribeStackSetOperationResponse>")
		default:
			http.Error(w, "unexpected action: "+r.Form.Get("Action"), http.StatusBadRequest)
		}
	}))
	defer server.Close()

	t.Setenv("AWS_ENDPOINT_URL_CLOUDFORMATION", server.URL)
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	t.Setenv("AWS_DEFAULT_REGION", "us-east-1")
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	t.Setenv("AWS_CONFIG_FILE", t.TempDir()+"/config")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", t.TempDir()+"/credentials")
	t.Setenv("AWS_PROFILE", "")

	err := cfn.CreateStackSetInstances(cfn.StackSetInstancesConfig{
		StackSetName: "test-stackset",
		Regions:      []string{"us-east-1"},
		CallAs:       types.CallAsDelegatedAdmin,
	}, true)
	if err != nil {
		t.Fatalf("CreateStackSetInstances returned error: %v", err)
	}
	if describeCallAs != string(types.CallAsDelegatedAdmin) {
		t.Fatalf("DescribeStackSetOperation CallAs = %q, want %q", describeCallAs, types.CallAsDelegatedAdmin)
	}
}
