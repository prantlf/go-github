# GitHub Project Library for Go

Several functions for managing GitHub projects.

## Synopsis

```go
import (
	"encoding/json"

	"github.com/prantlf/go-github"
)

// Get repository path, for example: "prantlf/go-github"
gitPath, err := github.FindGit()
repoPath, err := github.GetRepoPath(gitPath)

// Get authorisation token from environment variables GITHUB_TOKEN or GH_TOKEN
ghToken, err := github.GetGhToken()

// Get tag of the latest release
output, err := github.GetLatestRelease(repoPath, ghToken)
var release struct {
	TagName string `json:"tag_name"`
}
err = json.Unmarshal([]byte(output), &release)
tag := release.TagName
```

## Installation

```txt
go get github.com/prantlf/go-github
```

Regular expressions are evaluated by [PCRE2] using [go-pcre]. The library and its headers have to be installed and [cgo] enabled:

```txt
brew install pcre2              # macOS
sudo apt-get install libpcre2-dev # Debian/Ubuntu
```

## API

The following functions are exported:

    FindGit() (string, error)
    GetRepoURL(gitDir string) (string, error)
    CutRepoPath(repoURL string) (string, error)
    GetRepoPath(gitDir string) (string, error)
    IsGitHub(repoURL string) bool
    IsGitLab(repoURL string) bool
    GetGhToken() (string, error)

    GetRelease(repo string, token string, tag string) (string, error)
    GetLatestRelease(repo string, token string) (string, error)
    CreateRelease(repo string, token string, tag string, ver string, log string) (string, error)
    ListAssets(repo string, token string, id int) (string, error)
    DeleteAsset(repo string, token string, id int) error
    DownloadAsset(url string, token string) ([]byte, error)
    UploadAsset(repo string, token string, id int, name string, data []byte, typ string) (string, error)

Functions communicating with GitHub return the JSON response as a string. `GetRelease` and `GetLatestRelease` return an empty string if the release doesn't exist.

Debug logging can be enabled by setting the environment variable `DEBUG=github`. See [go-debug] for more information.

## Contributing

In lieu of a formal styleguide, take care to maintain the existing coding style. Lint and test your code. Tests load environment variables from `.env` files in the current and in the home directories, if they exist. Tests communicating with GitHub need `GITHUB_TOKEN` or `GH_TOKEN`.

## License

Copyright (c) 2026 Ferdinand Prantl

Licensed under the MIT license.

[PCRE2]: https://www.pcre.org/
[go-pcre]: https://github.com/GRbit/go-pcre
[go-debug]: https://github.com/prantlf/go-debug
[cgo]: https://pkg.go.dev/cmd/cgo
