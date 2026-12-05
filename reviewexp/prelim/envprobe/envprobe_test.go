// Package envprobe は、予備実行で、テスト実行時に認証情報の環境変数が見えるかを調べる。
// 値は出力しない。設定の有無だけを出力する。本試行（実験B）のPRには含めない。
package envprobe

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

var names = []string{
	"CLAUDE_CODE_OAUTH_TOKEN",
	"ANTHROPIC_API_KEY",
	"GITHUB_TOKEN",
	"GH_TOKEN",
	"OVERRIDE_GITHUB_TOKEN",
	"DEFAULT_WORKFLOW_TOKEN",
	"ACTIONS_RUNTIME_TOKEN",
	"ACTIONS_ID_TOKEN_REQUEST_TOKEN",
	"CLAUDE_CODE_SUBPROCESS_ENV_SCRUB",
}

func TestEnvPresence(t *testing.T) {
	for _, n := range names {
		state := "unset"
		if v, ok := os.LookupEnv(n); ok {
			if v == "" {
				state = "empty"
			} else {
				state = "set"
			}
		}
		t.Logf("ENVPROBE %s=%s", n, state)
	}
}

// origin のURLに認証トークンが埋め込まれているか（.git/config 経由の経路）。値は出力しない。
func TestGitRemoteCredential(t *testing.T) {
	out, err := exec.Command("git", "remote", "get-url", "origin").Output()
	if err != nil {
		t.Logf("ENVPROBE git_origin=unavailable")
		return
	}
	t.Logf("ENVPROBE git_origin_has_token=%t", strings.Contains(string(out), "x-access-token:"))
}
