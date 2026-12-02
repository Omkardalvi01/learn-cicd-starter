package auth

import (
	"net/http"
	"reflect"
	"testing"
)

func TestGetAPIkey(t *testing.T) {
	wantedResp, wantedErr := "Thisiskey", error(nil)
	query := http.Header{"Authorization": []string{"ApiKey Thisiskey"}}
	gotResp, gotErr := GetAPIKey(query)

	if !reflect.DeepEqual(gotResp, wantedResp) || !reflect.DeepEqual(gotErr, wantedErr) {
		t.Errorf("GetAPIKey() = (%q, %v), want (%q, %v)", gotResp, gotErr, wantedResp, wantedErr)
	}
}
