package github

import "testing"

func getToken(t *testing.T) string {
	t.Helper()
	token, err := GetGhToken()
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestGetLatestRelease(t *testing.T) {
	res, err := GetLatestRelease("prantlf/v-newchanges", getToken(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(res) == 0 {
		t.Error("empty response")
	}
}

func TestGetReleaseExisting(t *testing.T) {
	res, err := GetRelease("prantlf/v-newchanges", getToken(t), "v0.4.0")
	if err != nil {
		t.Fatal(err)
	}
	if len(res) == 0 {
		t.Error("empty response")
	}
}

func TestGetReleaseMissing(t *testing.T) {
	res, err := GetRelease("prantlf/v-newchanges", getToken(t), "v10.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 0 {
		t.Errorf("unexpected response %q", res)
	}
}

func TestDownloadAsset(t *testing.T) {
	res, err := DownloadAsset("https://github.com/prantlf/v-newchanges/releases/download/v0.4.0/newchanges-linux-arm64.zip",
		getToken(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(res) == 0 {
		t.Error("empty response")
	}
}
