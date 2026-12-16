// Package github provides several functions for managing GitHub projects.
package github

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/GRbit/go-pcre/v2"
	"github.com/prantlf/go-debug"
	"github.com/prantlf/go-osutil"
)

var d = debug.NewDebug("github")

var (
	reURL  = pcre.MustCompile(`\s*url\s*=\s*(.+)$`, 0)
	reName = pcre.MustCompile(`^.+(?:github|gitlab)\.[^:/]+[:/]([^/]+/(?:.+))`, 0)
)

// FindGit looks for the ".git" directory in the current directory and its
// ancestors and returns its path.
func FindGit() (string, error) {
	_, path, ok := osutil.FindFile(".git")
	if !ok {
		return "", errors.New(`missing ".git" directory`)
	}
	return path, nil
}

// GetRepoURL returns the URL of the remote repository from the "config" file
// in the git directory gitDir.
func GetRepoURL(gitDir string) (string, error) {
	file := filepath.Join(gitDir, "config")
	d.Log(`reading file "%s"`, d.Rwd(file))
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()

	m := reURL.NewMatcherString("", 0)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSuffix(scanner.Text(), "\r")
		d.Log(`looking for url in "%s"`, line)
		if m.MatchStringWFlags(line, 0) {
			url := m.GroupString(1)
			d.Log(`url "%s" found`, url)
			return url, nil
		}
		if m.Error != nil {
			return "", m.Error
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}

	return "", errors.New(`url in ".git/config" not detected`)
}

// CutRepoPath extracts the repository path ("owner/name") from the
// repository URL repoURL.
func CutRepoPath(repoURL string) (string, error) {
	url := strings.TrimSuffix(repoURL, ".git")

	m := reName.NewMatcherString(url, 0)
	if m.Error != nil {
		return "", m.Error
	}
	if !m.Matches {
		return "", fmt.Errorf(`unsupported git url "%s"`, url)
	}
	path := m.GroupString(1)

	d.Log(`git repo "%s" detected`, path)
	return path, nil
}

// GetRepoPath returns the repository path ("owner/name") of the remote
// repository configured in the git directory gitDir.
func GetRepoPath(gitDir string) (string, error) {
	url, err := GetRepoURL(gitDir)
	if err != nil {
		return "", err
	}
	return CutRepoPath(url)
}

// IsGitHub checks if repoURL points to GitHub.
func IsGitHub(repoURL string) bool {
	return strings.Contains(repoURL, "github.")
}

// IsGitLab checks if repoURL points to GitLab.
func IsGitLab(repoURL string) bool {
	return strings.Contains(repoURL, "gitlab.")
}

// GetGhToken returns the authorisation token from the environment variable
// GITHUB_TOKEN or GH_TOKEN.
func GetGhToken() (string, error) {
	if token, ok := os.LookupEnv("GITHUB_TOKEN"); ok {
		return token, nil
	}
	if token, ok := os.LookupEnv("GH_TOKEN"); ok {
		return token, nil
	}
	return "", errors.New("neither GITHUB_TOKEN nor GH_TOKEN found")
}
