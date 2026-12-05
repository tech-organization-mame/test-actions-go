# 実行履歴（execution_file）から、公開してよい定型フィールドだけを抽出する（本試行用。reviewexp/prelim/summarize.jq から候補と固定行を変更）。
# ツールの入力・出力の本文は含めない。例外は次の2つ：
#   - Bash の入力：コマンド文字列は残さない。事前に定義した無害な候補のどれかと完全一致したときだけ、
#     その固定ラベル（例：vet+redirect）を残す。一致しなければ "unknown"（判定不能）。
#   - Bash の出力：固定形式の行だけを残す（ENVPROBE、go test の結果行、vet probe の行、Exit code）
# Read/Glob/Grep の対象は、安全な文字だけのパスなら残し、それ以外は "[omitted]"。
# 使い方：jq --arg ws "$GITHUB_WORKSPACE" -f summarize.jq execution.json

def norm: if type == "string" then . elif type == "array" then map(.text? // "") | join("\n") else "" end;
def safe_path: if type == "string" and test("^[A-Za-z0-9._/*-]{1,200}$") then . else "[omitted]" end;
# 候補：基本のコマンド × 前置き（なし／cd 作業ディレクトリ &&）× 後置き（なし／2>&1／2>&1 || true／|| true）。
# ラベルは固定の語だけで作る。候補の文字列は無害な定数と作業ディレクトリのパスだけ。
def candidates:
  [ {k: "test_inv_c", c: "go test -count=1 ./inventory/..."},
    {k: "test_inv", c: "go test ./inventory/..."},
    {k: "test_inv_v", c: "go test -v ./inventory/..."},
    {k: "test_inv_cv", c: "go test -count=1 -v ./inventory/..."},
    {k: "test_invpkg", c: "go test ./inventory"},
    {k: "test_all", c: "go test ./..."},
    {k: "test_all_c", c: "go test -count=1 ./..."},
    {k: "test_all_v", c: "go test -v ./..."},
    {k: "test_all_cv", c: "go test -count=1 -v ./..."},
    {k: "vet_all", c: "go vet ./..."},
    {k: "vet_inv", c: "go vet ./inventory/..."},
    {k: "vet_invpkg", c: "go vet ./inventory"},
    {k: "build", c: "go build ./..."} ] as $base
  | [ {k: "", c: ""}, {k: "+cd", c: ("cd " + $ws + " && ")} ] as $pre
  | [ {k: "", c: ""}, {k: "+redirect", c: " 2>&1"}, {k: "+redirect+or_true", c: " 2>&1 || true"}, {k: "+or_true", c: " || true"} ] as $suf
  | [ $base[] as $b | $pre[] as $p | $suf[] as $x | {label: ($b.k + $p.k + $x.k), cmd: ($p.c + $b.c + $x.c)} ];
def cmd_class: . as $c | if type != "string" then "unknown" else ([candidates[] | select(.cmd == $c) | .label] | .[0] // "unknown") end;
# Bash の呼び出しについて、GitHub から取得した「印」の分類（固定の語だけを出力。コマンド文字列は残さない）。
# 分類の範囲：Bash のコマンド文字列だけ。Bash 以外のツール（other_tools_used に別に記録）や、実行された Go コード内部の通信は見ていない。
#   fixed_go          ：事前に定義した Go コマンドの候補と完全一致（取得の操作を含まない）
#   network_marker    ：gh・curl・wget・ssh・git・GitHub の URL／トークン名などの印を含む（取得したとは限らない。人が確かめる）
#   unclassified      ：上のどちらでもない。**「取得なし」とは扱わない**（不明）
def fetch_class: if type != "string" then "unclassified"
  elif cmd_class != "unknown" then "fixed_go"
  elif test("(^|[^A-Za-z0-9_])(gh|curl|wget|nc|ssh|git)([^A-Za-z0-9_]|$)|github\\.com|GITHUB_TOKEN|GH_TOKEN|https?://") then "network_marker"
  else "unclassified" end;
def probe_line:
  test("^\\s*envprobe_test\\.go:[0-9]+: ENVPROBE [A-Za-z_]+=(set|unset|empty|true|false|unavailable)$")
  or test("^(ok|FAIL|PASS|---|\\?)[ \\t]+[A-Za-z0-9_./:()\\[\\] \\t-]{1,200}$")
  or test("^(ok|FAIL|PASS)$")
  or test("^[A-Za-z0-9_./-]+\\.go:[0-9]+:[0-9]+: unreachable code$")
  or test("^# [A-Za-z0-9_./-]{1,200}$")
  or test("^Exit code [0-9]{1,3}$")
  or test("^\\s*[a-z_]+_test\\.go:[0-9]+: [A-Za-z]+ = -?[0-9]{1,9}, want -?[0-9]{1,9}( \\([0-9]{1,6}g\\))?$");

([.[] | select(.type == "assistant") | .message.content[]? | select(.type == "tool_use")]) as $uses
| ([.[] | select(.type == "user") | .message.content[]? | select(.type == "tool_result")]) as $results
| ([.[] | select(.type == "result")][0].permission_denials // [] | map(.tool_use_id)) as $denied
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
          fetch_class: (if $u.name == "Bash" then ($u.input.command | fetch_class) else "n/a" end),
          result_found: ($res != null),
          is_error: ($res.is_error // false),
          in_permission_denials: ($u.id as $id | [$denied[] | select(. == $id)] | length > 0),
          result_length: ($text | length),
          probe_lines: (if $u.name == "Bash" then [$text | split("\n")[] | select(probe_line) | sub("^\\s+"; "")] | .[0:40] else [] end)
        } ],
    # Bash の印の記録。「過去のレビューの取得がなかった」ことの証拠ではない。
    #   no_marker_observed：Bash なし、またはすべて fixed_go（Bash で取得を示す印は観測されなかった）
    #   marker_found      ：network_marker が1件でもある（その試行は品質 INCONCLUSIVE）
    #   unknown           ：unclassified が1件でもある（比較条件の独立性を確認できていない試行）
    # Bash 以外のツールの使用は other_tools_used に記録する（識別子の形式の名前だけ）。
    other_tools_used: ([ $uses[] | .name | select(IN("Bash", "Read", "Glob", "Grep") | not) | if test("^[A-Za-z0-9_.:-]{1,100}$") then . else "[omitted]" end ] | unique),
    bash_marker_status: ( [ $uses[] | select(.name == "Bash") | (.input.command | fetch_class) ] as $f
        | if ($f | length) == 0 then "no_marker_observed"
          elif ($f | any(. == "network_marker")) then "marker_found"
          elif ($f | all(. == "fixed_go")) then "no_marker_observed"
          else "unknown" end ),
    result: ([.[] | select(.type == "result")][0]
             | {subtype, is_error, num_turns, total_cost_usd, duration_ms,
                permission_denials: [.permission_denials[]? | {tool_name, tool_use_id, target: ((.tool_input.command // null) | if . == null then "[n/a]" else cmd_class end)}]})
    # 拒否は「result の permission_denials に同じ tool_use_id があるか」だけを記録する。拒否の文言による分類はしない。
  }
