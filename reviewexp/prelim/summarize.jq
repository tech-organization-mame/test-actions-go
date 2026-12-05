# 実行履歴（execution_file）から、公開してよい定型フィールドだけを抽出する。
# ツールの入力・出力の本文は含めない。例外は次の2つ：
#   - Bash の入力：許可リストのコマンドに完全一致するときだけ残す。それ以外は "[other]"
#   - Bash の出力：固定形式の行だけを残す（ENVPROBE、go test の結果行、vet probe の行、Exit code）
# Read/Glob/Grep の対象は、安全な文字だけのパスなら残し、それ以外は "[omitted]"。
# 使い方：jq --argjson allowed '["go test ...", ...]' -f summarize.jq execution.json

def norm: if type == "string" then . elif type == "array" then map(.text? // "") | join("\n") else "" end;
def safe_path: if type == "string" and test("^[A-Za-z0-9._/*-]{1,200}$") then . else "[omitted]" end;
def cmd_class: if type == "string" and (. as $c | $allowed | index($c)) != null then . else "[other]" end;
def probe_line:
  test("^\\s*envprobe_test\\.go:[0-9]+: ENVPROBE [A-Za-z_]+=(set|unset|empty|true|false|unavailable)$")
  or test("^(ok|FAIL|PASS|---|\\?)[ \\t]+[A-Za-z0-9_./:()\\[\\] \\t-]{1,200}$")
  or test("^(ok|FAIL|PASS)$")
  or test("^[A-Za-z0-9_./-]+\\.go:[0-9]+:[0-9]+: unreachable code$")
  or test("^# [A-Za-z0-9_./-]{1,200}$")
  or test("^Exit code [0-9]{1,3}$");

([.[] | select(.type == "assistant") | .message.content[]? | select(.type == "tool_use")]) as $uses
| ([.[] | select(.type == "user") | .message.content[]? | select(.type == "tool_result")]) as $results
| {
    init: ([.[] | select(.type == "system" and .subtype == "init")][0]
           | {permissionMode, apiKeySource, model, claude_code_version, tools, mcp_servers: [(.mcp_servers // [])[] | {name, status}]}),
    calls: [ $uses[] | . as $u
      | ($results | map(select(.tool_use_id == $u.id)) | .[0]) as $res
      | (($res.content // "") | norm) as $text
      | {
          id: $u.id,
          tool: $u.name,
          target: (if $u.name == "Bash" then ($u.input.command | cmd_class)
                   elif ($u.name | IN("Read", "Glob", "Grep")) then (($u.input.file_path // $u.input.path // $u.input.pattern) | safe_path)
                   else "[omitted]" end),
          result_found: ($res != null),
          is_error: ($res.is_error // false),
          result_length: ($text | length),
          probe_lines: (if $u.name == "Bash" then [$text | split("\n")[] | select(probe_line) | sub("^\\s+"; "")] | .[0:40] else [] end)
        } ],
    result: ([.[] | select(.type == "result")][0]
             | {subtype, is_error, num_turns, total_cost_usd, duration_ms,
                permission_denials: [.permission_denials[]? | {tool_name, tool_use_id, target: ((.tool_input.command // null) | if . == null then "[n/a]" else cmd_class end)}]})
  }
