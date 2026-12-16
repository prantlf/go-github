package github

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindGit(t *testing.T) {
	path, err := FindGit()
	if err != nil {
		t.Fatal(err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if expected := filepath.Join(cwd, ".git"); path != expected {
		t.Errorf("expected %q, got %q", expected, path)
	}
}

func TestGetRepoURL(t *testing.T) {
	gitDir, err := FindGit()
	if err != nil {
		t.Fatal(err)
	}
	url, err := GetRepoURL(gitDir)
	if err != nil {
		t.Fatal(err)
	}
	if url != "git@github.com:prantlf/go-github.git" && url != "https://github.com/prantlf/go-github" {
		t.Errorf("unexpected url %q", url)
	}
}

func TestGetRepoPath(t *testing.T) {
	gitDir, err := FindGit()
	if err != nil {
		t.Fatal(err)
	}
	path, err := GetRepoPath(gitDir)
	if err != nil {
		t.Fatal(err)
	}
	if path != "prantlf/go-github" {
		t.Errorf("unexpected path %q", path)
	}
}

func TestIsGitHub(t *testing.T) {
	if !IsGitHub("github.com") {
		t.Error("github.com not detected")
	}
	if IsGitHub("gitlab.com") {
		t.Error("gitlab.com detected")
	}
}

func TestIsGitLab(t *testing.T) {
	if !IsGitLab("gitlab.com") {
		t.Error("gitlab.com not detected")
	}
	if IsGitLab("github.com") {
		t.Error("github.com detected")
	}
}

func TestGetGhToken(t *testing.T) {
	token, err := GetGhToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(token) == 0 {
		t.Error("empty token")
	}
}
