package watch_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/awesome-foundation/cfnrain/internal/aws"
	"github.com/awesome-foundation/cfnrain/internal/cmd/watch"
)

func Example_watch_help() {
	os.Args = []string{
		os.Args[0],
		"--help",
	}

	watch.Cmd.Execute()
	// Output:
	// Repeatedly displays the status of a CloudFormation stack. Useful for watching the progress of a deployment started from outside of Rain.
	//
	// Usage:
	//   watch <stack>
	//
	// Flags:
	//   -h, --help[=true|false]   help for watch
	//   -w, --wait[=true|false]   wait for changes to begin rather than refusing to watch an unchanging stack
}

func TestWaitForStackThatDoesNotExistYet(t *testing.T) {
	const stackID = "arn:aws:cloudformation:us-east-1:000000000000:stack/test-stack/test-id"
	var actions []string
	describes := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
			return
		}
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "text/xml")
		switch action {
		case "DescribeStacks":
			describes++
			switch describes {
			case 1, 2:
				// The stack does not exist yet
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprintf(w, `<ErrorResponse><Error><Type>Sender</Type><Code>ValidationError</Code><Message>Stack with id test-stack does not exist</Message></Error><RequestId>test</RequestId></ErrorResponse>`)
			case 3, 4:
				// The stack has appeared and is being created
				fmt.Fprintf(w, `<DescribeStacksResponse><DescribeStacksResult><Stacks><member><StackId>%s</StackId><StackName>test-stack</StackName><StackStatus>CREATE_IN_PROGRESS</StackStatus></member></Stacks></DescribeStacksResult></DescribeStacksResponse>`, stackID)
			default:
				// Creation has finished
				fmt.Fprintf(w, `<DescribeStacksResponse><DescribeStacksResult><Stacks><member><StackId>%s</StackId><StackName>test-stack</StackName><StackStatus>CREATE_COMPLETE</StackStatus></member></Stacks></DescribeStacksResult></DescribeStacksResponse>`, stackID)
			}
		case "DescribeStackResources":
			fmt.Fprint(w, `<DescribeStackResourcesResponse><DescribeStackResourcesResult><StackResources/></DescribeStackResourcesResult></DescribeStackResourcesResponse>`)
		case "DescribeChangeSet":
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `<ErrorResponse><Error><Type>Sender</Type><Code>ChangeSetNotFound</Code><Message>not found</Message></Error><RequestId>test</RequestId></ErrorResponse>`)
		default:
			t.Errorf("unexpected CloudFormation action %q", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	configureAWS(t, server.URL)

	if err := watch.Cmd.Flags().Set("wait", "true"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = watch.Cmd.Flags().Set("wait", "false") })

	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("watch --wait panicked: %v (actions: %v)", r, actions)
			}
		}()
		watch.Cmd.Run(watch.Cmd, []string{"test-stack"})
	}()

	if describes < 4 {
		t.Fatalf("DescribeStacks calls = %d, want at least 4 (missing, missing, creating, complete); actions: %v", describes, actions)
	}
	if len(actions) == 0 || actions[0] != "DescribeStacks" {
		t.Fatalf("first action = %v, want DescribeStacks; actions: %v", actions, actions)
	}
}

func TestWaitForStackThatSettlesBeforeStatusRead(t *testing.T) {
	const stackID = "arn:aws:cloudformation:us-east-1:000000000000:stack/test-stack/test-id"
	describes := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
			return
		}
		w.Header().Set("Content-Type", "text/xml")
		switch r.Form.Get("Action") {
		case "DescribeStacks":
			describes++
			if describes == 1 {
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprint(w, `<ErrorResponse><Error><Type>Sender</Type><Code>ValidationError</Code><Message>Stack with id test-stack does not exist</Message></Error><RequestId>test</RequestId></ErrorResponse>`)
				return
			}
			fmt.Fprintf(w, `<DescribeStacksResponse><DescribeStacksResult><Stacks><member><StackId>%s</StackId><StackName>test-stack</StackName><StackStatus>CREATE_COMPLETE</StackStatus></member></Stacks></DescribeStacksResult></DescribeStacksResponse>`, stackID)
		case "DescribeStackResources":
			fmt.Fprint(w, `<DescribeStackResourcesResponse><DescribeStackResourcesResult><StackResources/></DescribeStackResourcesResult></DescribeStackResourcesResponse>`)
		case "DescribeChangeSet":
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `<ErrorResponse><Error><Type>Sender</Type><Code>ChangeSetNotFound</Code><Message>not found</Message></Error><RequestId>test</RequestId></ErrorResponse>`)
		default:
			t.Errorf("unexpected CloudFormation action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	configureAWS(t, server.URL)

	if err := watch.Cmd.Flags().Set("wait", "true"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = watch.Cmd.Flags().Set("wait", "false") })

	watch.Cmd.Run(watch.Cmd, []string{"test-stack"})

	if describes != 4 {
		t.Fatalf("DescribeStacks calls = %d, want 4 (initial lookup, waiter, status, final status)", describes)
	}
}

func configureAWS(t *testing.T, endpoint string) {
	t.Helper()
	t.Setenv("AWS_ENDPOINT_URL_CLOUDFORMATION", endpoint)
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	t.Setenv("AWS_DEFAULT_REGION", "us-east-1")
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	t.Setenv("AWS_CONFIG_FILE", t.TempDir()+"/config")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", t.TempDir()+"/credentials")
	t.Setenv("AWS_PROFILE", "")

	// Force a reload because the AWS configuration is cached between tests.
	aws.NamedConfig(t.Name())
}
