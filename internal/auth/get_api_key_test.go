package auth

import (
	"net/http"
	"reflect"
	"testing"
)

func TestGetAPIkey(t *testing.T) {
	wantedResp := []string{"Thisiskey", "", ""}
	wantedErr := []error{error(nil), ErrNoAuthHeaderIncluded, ErrMalformedheader}
	query := make([]http.Header, 3, 3)
	query[0] = http.Header{"Authorization": []string{"ApiKey Thisiskey"}}
	query[1] = http.Header{"Authoriztion": []string{"ApiKey Thisiskey"}}
	query[2] = http.Header{"Authorization": []string{"ApiKy Thisiskey"}}

	for i := 0; i < 3; i++ {
		gotResp, gotErr := GetAPIKey(query[i])
		if !reflect.DeepEqual(gotResp, wantedResp[i]) || !reflect.DeepEqual(gotErr, wantedErr[i]) {
			t.Errorf("GetAPIKey() = (%q, %v), want (%q, %v)", gotResp, gotErr, wantedResp, wantedErr)
		}
	}

}
