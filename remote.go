package github

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const apiVersion = "2022-11-28"

type response struct {
	statusCode int
	statusMsg  string
	body       []byte
}

func request(method string, url string, token string, accept bool, contentType string, data []byte) (*response, error) {
	var body io.Reader
	if data != nil {
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	if accept {
		req.Header.Set("Accept", "application/vnd.github+json")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if len(contentType) > 0 {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("X-GitHub-Api-Version", apiVersion)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	statusMsg := strings.TrimPrefix(res.Status, strconv.Itoa(res.StatusCode)+" ")
	return &response{res.StatusCode, statusMsg, resBody}, nil
}

// GetRelease returns the JSON description of the release with the tag tag
// in the repository repo. If no such release exists, an empty string is
// returned.
func GetRelease(repo string, token string, tag string) (string, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/tags/%s", repo, tag)
	d.Log(`getting "%s"`, url)
	res, err := request(http.MethodGet, url, token, true, "", nil)
	if err != nil {
		return "", err
	}
	d.Log(`received "%s"`, res.body)
	switch res.statusCode {
	case http.StatusOK:
		return string(res.body), nil
	case http.StatusNotFound:
		return "", nil
	}
	return "", fmt.Errorf("enquiring %s from %s failed: %d (%s)", tag, repo, res.statusCode, res.statusMsg)
}

// GetLatestRelease returns the JSON description of the latest release in the
// repository repo. If no release exists, an empty string is returned.
func GetLatestRelease(repo string, token string) (string, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo)
	d.Log(`getting "%s"`, url)
	res, err := request(http.MethodGet, url, token, true, "", nil)
	if err != nil {
		return "", err
	}
	d.Log(`received "%s"`, res.body)
	switch res.statusCode {
	case http.StatusOK:
		return string(res.body), nil
	case http.StatusNotFound:
		return "", nil
	}
	return "", fmt.Errorf("enquiring latest release from %s failed: %d (%s)", repo, res.statusCode, res.statusMsg)
}

// CreateRelease creates a release with the tag tag, the name ver and the
// description log in the repository repo and returns its JSON description.
func CreateRelease(repo string, token string, tag string, ver string, log string) (string, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases", repo)
	data, err := stringify(struct {
		TagName string `json:"tag_name"`
		Name    string `json:"name"`
		Body    string `json:"body"`
	}{tag, ver, log})
	if err != nil {
		return "", err
	}
	d.Log(`posting "%s" to "%s"`, data, url)
	res, err := request(http.MethodPost, url, token, true, "application/json", data)
	if err != nil {
		return "", err
	}
	d.Log(`received "%s"`, res.body)
	if res.statusCode == http.StatusCreated {
		return string(res.body), nil
	}
	return "", fmt.Errorf("creating %s to %s failed: %d (%s)", tag, repo, res.statusCode, res.statusMsg)
}

// DownloadAsset downloads the release asset from url and returns its content.
func DownloadAsset(url string, token string) ([]byte, error) {
	d.Log(`getting "%s"`, url)
	res, err := request(http.MethodGet, url, token, false, "", nil)
	if err != nil {
		return nil, err
	}
	d.Log(`received "%d" bytes`, len(res.body))
	if res.statusCode == http.StatusOK {
		return res.body, nil
	}
	return nil, fmt.Errorf("downloading %s failed: %d (%s)", url, res.statusCode, res.statusMsg)
}

// UploadAsset uploads data of the content type typ as an asset with the name
// name to the release with the id id in the repository repo and returns the
// JSON description of the asset. If the asset already exists, the JSON
// description of the existing asset is returned.
func UploadAsset(repo string, token string, id int, name string, data []byte, typ string) (string, error) {
	url := fmt.Sprintf("https://uploads.github.com/repos/%s/releases/%d/assets?name=%s", repo, id, url.QueryEscape(name))
	d.Log(`posting "%s" to "%s"`, name, url)
	if data == nil {
		data = []byte{}
	}
	res, err := request(http.MethodPost, url, token, true, typ, data)
	if err != nil {
		return "", err
	}
	d.Log(`received "%s"`, res.body)
	if res.statusCode == http.StatusCreated {
		return string(res.body), nil
	}
	if res.statusCode == http.StatusUnprocessableEntity {
		asset, err := getAssetByName(repo, token, id, name)
		if err != nil {
			return "", err
		}
		if len(asset) > 0 {
			return asset, nil
		}
	}
	return "", fmt.Errorf(`adding "%s" to release %d in %s failed: %d (%s)`, name, id, repo, res.statusCode, res.statusMsg)
}

func getAssetByName(repo string, token string, id int, name string) (string, error) {
	assets, err := ListAssets(repo, token, id)
	if err != nil {
		return "", err
	}
	var assetObjects []json.RawMessage
	if err := json.Unmarshal([]byte(assets), &assetObjects); err != nil {
		return "", err
	}
	for _, assetObject := range assetObjects {
		var asset struct {
			Name *string `json:"name"`
		}
		if err := json.Unmarshal(assetObject, &asset); err != nil {
			return "", err
		}
		if asset.Name == nil {
			return "", fmt.Errorf(`missing "name" in asset of release %d in %s`, id, repo)
		}
		if name == *asset.Name {
			var buf bytes.Buffer
			if err := json.Compact(&buf, assetObject); err != nil {
				return "", err
			}
			return buf.String(), nil
		}
	}
	return "", nil
}

// DeleteAsset deletes the release asset with the id id from the repository
// repo.
func DeleteAsset(repo string, token string, id int) error {
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/assets/%d", repo, id)
	d.Log(`deleting asset "%d" from "%s"`, id, repo)
	res, err := request(http.MethodDelete, url, token, true, "", nil)
	if err != nil {
		return err
	}
	d.Log(`received "%s"`, res.body)
	if res.statusCode == http.StatusNoContent {
		return nil
	}
	return fmt.Errorf("deleting asset %d from %s failed: %d (%s)", id, repo, res.statusCode, res.statusMsg)
}

// ListAssets returns the JSON array describing the assets of the release with
// the id id in the repository repo.
func ListAssets(repo string, token string, id int) (string, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/%d/assets", repo, id)
	d.Log(`getting "%s"`, url)
	res, err := request(http.MethodGet, url, token, true, "", nil)
	if err != nil {
		return "", err
	}
	d.Log(`received "%s"`, res.body)
	if res.statusCode == http.StatusOK {
		return string(res.body), nil
	}
	return "", fmt.Errorf("listing assets from %s, release %d failed: %d (%s)", repo, id, res.statusCode, res.statusMsg)
}

func stringify(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte{'\n'}), nil
}
