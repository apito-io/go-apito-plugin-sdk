package sdk

import (
	"context"
	"testing"
)

func TestRESTAccessDefaultsProtected(t *testing.T) {
	plugin := Init("test-plugin", "1.0.0", "")
	plugin.RegisterRESTAPI(GETEndpoint("/config", "config").Build(), func(context.Context, map[string]interface{}) (interface{}, error) {
		return nil, nil
	})

	if got := plugin.restAPIs[0].Schema["_apito"].(map[string]interface{})["access"]; got != RESTAccessProtected {
		t.Fatalf("access=%v", got)
	}
}

func TestRESTAccessCanBeExplicitlyPublic(t *testing.T) {
	plugin := Init("test-plugin", "1.0.0", "")
	plugin.RegisterRESTAPI(
		GETEndpoint("/callback", "callback").WithAccess(RESTAccessPublic).Build(),
		func(context.Context, map[string]interface{}) (interface{}, error) {
			return nil, nil
		},
	)

	apito := plugin.restAPIs[0].Schema["_apito"].(map[string]interface{})
	if apito["version"] != float64(RESTAccessSchemaVersion) {
		t.Fatalf("version=%v", apito["version"])
	}
	if apito["access"] != RESTAccessPublic {
		t.Fatalf("access=%v", apito["access"])
	}
}
