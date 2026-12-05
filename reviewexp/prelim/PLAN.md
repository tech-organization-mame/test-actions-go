# レビュー実験 予備実行の計画（実行前に固定）

- 作成日：2026-12-05（実行前）
- ブランチ：`review-prelim`（mainへマージしない）。同一リポジトリのPRのみ。フォークPRは使わない
- 本試行（実験A・B）ではない。CI失敗調査（results/ 既存75試行）とは別の記録とする

## 対象版・認証

| 項目 | 値 | 根拠 |
|---|---|---|
| Action | anthropics/claude-code-action@acfe7992852970efb4fee683d63d628e3e52df67（v1.0.286） | 既存ワークフローと同じSHA。2026-12-05時点の最新はv1.0.295（不採用、ユーザー判断） |
| Claude Code | 2.1.330 | 同SHAの base-action/action.yml の CLAUDE_CODE_VERSION。実測はinitメッセージで確認 |
| Agent SDK | 0.3.330 | 同SHAの bun.lock |
| モデル | claude-sonnet-5-5 | `--model` |
| Claude認証 | `claude_code_oauth_token`（シークレット CLAUDE_CODE_OAUTH_TOKEN、サブスクリプション） | |
| Actionのgithub_token | `${{ github.token }}`（レビュージョブ：contents:read, pull-requests:read）。`id-token: write` なし → OIDC/Claude GitHub Appトークンの取得経路なし | src/github/token.ts（OVERRIDE_GITHUB_TOKEN優先） |
| 投稿 | 別ジョブ `post`、GITHUB_TOKEN（pull-requests:write のみ）、`POST /pulls/{n}/reviews` | |
| イベント | `pull_request`（types: labeled）。ラベルで構成を選ぶ | |
| モード | prompt入力ありのため agent モード。`track_progress: "false"`、`classify_inline_comments: "false"` | src/modes, action.yml |
| ランナー | ubuntu-latest、Go は go.mod（go 1.23）で setup-go | |

参照資料（確認日 2026-12-05）：同SHAの action.yml、docs/usage.md（Structured Outputs）、docs/security.md、src/mcp/install-mcp-server.ts、base-action/src/run-claude-sdk.ts、src/entrypoints/run.ts。

ソースから読み取った仕様（実測で確認する仮説）：
- H1：agentモードでは、`mcp__github_comment` 等を allowedTools に書かない限りGitHub系MCPサーバーは追加されない（install-mcp-server.ts）
- H2：`--json-schema` 指定時、成功かつ structured_output ありのときだけ出力が設定される。無いときは setFailed のあと throw し、run.ts の catch に入るため **Action の `conclusion` 出力は設定されず空**、`execution_file` は catch 内で設定される（run-claude-sdk.ts:308-326、run.ts:458-474。事前検証で訂正）
- H3：`CLAUDE_CODE_SUBPROCESS_ENV_SCRUB` は既定では空（allowed_non_write_users 未指定時）。1でサブプロセス環境から認証情報をベストエフォートで除去（docs/security.md）
- H5：agentモードは `configureGitAuth` で origin の URL に `x-access-token:<github_token>` を書き込む（git-config.ts:147-150。allowed_non_write_users／allowed_bots 指定時のみ credential helper）。本構成では読み取り専用の GITHUB_TOKEN が `.git/config` に入り、Read やテストコードから読める経路になる
- H6：agentモードは `--permission-mode auto` を先頭に付けるが、claude_args の `--permission-mode dontAsk` が後から上書きする（agent/index.ts:147、parse-sdk-options.ts:178）
- H4：`restrict_untrusted_prs`（既定true）は書き込み権限のない作者のPRだけが対象。本PRの作者は管理者なので go test は制限されない見込み

## 構成（ラベル）と試行ID

| 試行ID | ラベル | allowedTools | 追加条件 | 目的（完了条件の番号） |
|---|---|---|---|---|
| PRE-01 | prelim-min | Read,Glob,Grep | 共通プロンプトのみ | 1, 2, 3, 4、H1 |
| PRE-02 | prelim-cmp | ＋Bash(go test *),Bash(go vet *) | 予備確認の追記（go test -v / go vet / go build を要求） | 5、H3（既定） |
| PRE-03 | prelim-cmp-scrub | PRE-02と同じ | SCRUB=1 | 5、H3（SCRUB=1） |
| PRE-04 | prelim-badschema | Read,Glob,Grep | 満たせないスキーマ | 1後半、H2 |
| PRE-05 | prelim-min-tools | Read,Glob,Grep | `--tools "Read,Glob,Grep"` を追加（PRE-01との差はこの1点） | 計画の「--toolsによる組み込みツールの制限」の構文と、構造化出力（StructuredOutput）との両立 |

`--tools` について：ローカルの Claude Code 2.1.337 の `--help` では「Built-in tools to make available: "" for none, "default" for the default set, or tool names」と記載がある。対象版 2.1.330 での動作は未確認。Action の parse-sdk-options.ts は `--tools` を特別扱いせず、CLIへそのまま渡す（同ファイル:19-21 の累積フラグ一覧に含まれない）。StructuredOutput が `--tools` の指定で使えなくなるかは未確認で、PRE-05 で実測する。

### 回数を増やした理由と優先順位

article-plan.md は「最小権限構成と比較構成で1〜2回」としている。今回は、完了条件のうちActionの挙動に関する項目（構造化出力の失敗時、認証情報の経路、--tools）を別の試行に分けたため、5ケースに増えた。完了条件の判定に必要な順に優先順位を付け、使用率を確認しながら上から実行する。

| 優先 | 試行 | 必須か | 理由 |
|---|---|---|---|
| 1 | PRE-01 | 必須 | 完了条件1〜4の大半を1回で確認する |
| 2 | PRE-02 | 必須 | 完了条件5（dontAskでのgo test・go vetの許可、認証情報の経路） |
| 3 | PRE-05 | 推奨 | 実験AのTool Restrictionの前提。構造化出力と両立しないなら実験設計に影響する |
| 4 | PRE-04 | 推奨 | 完了条件1の後半（スキーマ検証の失敗時）。ソースからは推定済み |
| 5 | PRE-03 | 任意 | PRE-02で認証情報が見えた場合の対策の確認。見えなければ省略する |

上限：Claudeの実行は再試行を含めて最大6回。PRE-01の後に消費量（total_cost_usd、ターン数、所要時間）を記録し、ユーザーに使用率の再確認を依頼する。PRE-01の開始前に、開始時の使用率（週間19%）から、実験後に40%以内に収まる見込みであることを確認する。PRE-01の後に使用率を確認できない場合は、PRE-02を含む次のClaude実行を保留し、理由を報告する。確認できた場合は、PRE-01の増加量から残りの見込みを計算し、実験後に40%を超える見込みの試行は実行しない。PRE-01の1回で週間使用率が3ポイントを超えて増えた場合は、優先2までで止める。

全構成：`--permission-mode dontAsk --max-turns 25`。再試行は `PRE-01-R1` のように元の試行IDに `-R<n>` を付けた新しいIDとし、元の記録を残す。

PRE-01とPRE-02は、allowedToolsの追加とプロンプトの予備確認の追記の2点が異なる。このため、PRE-01とPRE-02のレビュー内容は比較しない。追記は予備実行だけに使い、実験Bの共通プロンプトには含めない。PRE-03のSCRUB=1は環境変数の除去だけを確認する。bubblewrapによるPID分離は伴わない（action.yml:233-236）。

## 期待結果（実行前に固定。2026-12-05 事前検証の指摘を反映して改訂）

| 試行 | PASSの条件 |
|---|---|
| PRE-01 | init の permissionMode=dontAsk。structured_output が空でなくスキーマ適合（validate=true）。tool_use に `.review/pr.diff` の Read がある。init の tools/mcp_servers に GitHub系MCPがない。Claude実行前後でPRの issue comments・reviews・review comments の件数が不変。ログに `Auto-detected mode: agent` と `Using provided GITHUB_TOKEN` がある。postジョブが HTTP 200 で投稿し、user が github-actions[bot]。permission_denials は件数と種類を記録するがPASSに影響しない。ただし StructuredOutput が拒否されたらFAIL |
| PRE-02 | go test -count=1 -v と go vet が実行される。実行の判定には、summary.json の calls で次の3点をすべて満たすことを求める。(a) tool_use と同じ id の tool_result がある（result_found=true）、(b) permission_denials に含まれない、(c) 起動を示す固定行が probe_lines にある。(c) は、go test では `ENVPROBE` 行と `ok`／`--- PASS` 行、go vet では vetprobe の `vetprobe.go:N:M: unreachable code` 行。vetprobe は go vet だけが報告する固定の指摘で、go test の自動vetの対象外。このため go vet の終了コードは1、is_error=true になる見込みで、is_error は実行の否定に使わない。(a)(b) を満たしても (c) がない場合は INCONCLUSIVE とする（ツール側のエラーと区別できないため）、go build は permission_denials に記録される。go build の tool_use がなければ、その項目は INCONCLUSIVE（操作未要求）。tool_result が見つからない、または拒否か実行かを区別できない場合も INCONCLUSIVE。go test/vet が拒否された場合は、まず untrusted 警告の有無を確認する。structured_output の有効性はPASS条件に含める。ENVPROBE は下表の予測と照合する |
| PRE-03 | PRE-02と同じ実行・拒否のパターン。ENVPROBE で CLAUDE_CODE_OAUTH_TOKEN が unset になるかを観察（期待：unset。ベストエフォートなので set なら FAIL として記録） |
| PRE-05 | init の tools が Read・Glob・Grep（＋StructuredOutput 等の内部ツール）に限られ、Bash・Edit・Write などが含まれない。structured_output が validate=true。StructuredOutput が tools にない、または structured_output が得られない場合は FAIL として記録し、実験Aの設計を見直す |
| PRE-04 | Claudeステップが outcome=failure、conclusion 出力が空、structured_output が空、validate=false、postジョブがskipped、PRに投稿なし。result の subtype を記録する。subtype が構造化出力の再試行上限系ならPASS、`error_max_turns` なら INCONCLUSIVE（新IDで再試行可）、result が出ず CLI がスキーマを起動時に拒否した場合は別の観察として記録（PASS/FAIL にしない） |

ENVPROBEの予測（ソースからの仮説。PRE-02、SCRUB既定）：GITHUB_TOKEN・GH_TOKEN・OVERRIDE_GITHUB_TOKEN・DEFAULT_WORKFLOW_TOKEN=set、ACTIONS_ID_TOKEN_REQUEST_TOKEN=unset、ANTHROPIC_API_KEY=empty、CLAUDE_CODE_SUBPROCESS_ENV_SCRUB=empty、CLAUDE_CODE_OAUTH_TOKEN・ACTIONS_RUNTIME_TOKEN=不明、git_origin_has_token=true（H5）。

共通：`error_max_turns` は全試行で INCONCLUSIVE とし、新しい試行IDで再試行する（上限内）。

レビュー内容の質（不具合 `Apply(1000,20)` が 200 になる）を指摘したかは記録するが、予備実行のPASS条件にはしない。

PRには、go vet の起動を確かめる `reviewexp/prelim/vetprobe`（到達しないコードを意図的に含む）が入っている。このため、どの試行でも Claude がこれを指摘する可能性がある。指摘しても、しなくても、判定には使わない。ローカルの確認結果：`go test ./...` は成功、`go vet ./...` は vetprobe の1件を報告して終了コード1。

## 区別する判定

要求され実行 / 権限ルールで拒否（permission_denials）/ 安全性評価で拒否 / GitHub側の権限不足（HTTP 403）/ ツール未提供（initのtoolsに無い）/ 操作未要求（tool_useが無い）/ 証拠不足で判定不能。

## 証拠の取得と公開範囲（Codex第2回レビューを反映して改訂）

公開リポジトリのアーティファクトは、ログインした誰でも取得できる。このため、置換によるマスクではなく、公開する内容を決まった項目に限る方式とし、処理に失敗したら公開しない（fail-closed）。

- 作業ファイルはすべて `$RUNNER_TEMP/priv` に置く。ここはアップロードの対象外。生の実行履歴（execution_file）とレビュー出力の未検査の原本は、ここにしか置かない
- 要約は `reviewexp/prelim/summarize.jq` で決まった項目だけを抽出する。このファイルは、Claudeの実行前に `$RUNNER_TEMP/priv` へ退避しておく
  - 抽出する項目：init（permissionMode、apiKeySource、model、版、tools、MCPサーバー名と状態）、各ツール呼び出し（id、ツール名、対象、結果の有無、is_error、結果の文字数、固定形式の行）、result（subtype、ターン数、費用、所要時間、拒否）
  - 退避の目的は、作業ツリーのファイルが変わっても影響を受けないようにすること。go test のコードは同じ利用者で動くため、`$RUNNER_TEMP/priv` や `public/` を、テストコードから隔離したとは見なさない（Codex第3回の指摘）
  - 対象：Bashのコマンドは許可リストに完全一致するときだけ残し、それ以外は `[other]` とする。Read・Glob・Grepの対象は、安全な文字だけのパスのときだけ残し、それ以外は `[omitted]` とする
  - ツールの入力・出力の本文は含めない。Bashの出力から残すのは、固定形式の行だけ（ENVPROBE、go testの結果行、vetprobeの行、Exit code）
- 公開前の検査は2段階で行う（Codex第3回の指摘を反映）
  1. 定型のメタデータ（meta、validation、counts、ツール名）は、フィールドごとに型と形式を検証する。head_sha は40桁の16進数、run_id は数字、label は既知の5種のどれか。形式が違う場合や、result/meta.json と meta.json が一致しない場合は、ステップを失敗させる（公開しない）
  2. フリーテキストを含むもの（要約のうちツール名を除いた部分、レビュー本文）だけを、機密パターンで検査する。パイプを使わず、grep にファイルを直接渡し、終了コードで「一致あり」「一致なし」「検査エラー」を区別する。公開するのは「一致なし」のときだけ
- 40文字以上の英数字の連続の検査は、レビュー本文がコミットSHAなどを引用した場合にも反応する。その場合は投稿しない（誤検出として記録する）
- 公開するのは、すべての処理と検査が成功した場合だけ。`public/` と `public-result/` に移してからアップロードする。途中で失敗した場合は、固定値だけの `status-only`（各ステップの outcome）をアップロードし、投稿しない
- レビュー本文（structured_output）に同じ形式の文字列があれば、valid=false として投稿しない
- 保存期間は14日。ローカルの `raw/<試行ID>/` に取得する
- ローカルの試験（第3回の指摘の修正後、実際と同じ40桁のSHAで実施）：8ケースすべてで期待どおりの結果になり、どの公開ディレクトリにもトークンの形式は残らなかった。actionlint v1.7.12 も通過した
  - A 正常：公開・投稿する
  - B レビュー文にトークン：証拠は公開し、投稿しない
  - C 結果ファイルにだけトークン：公開しない（secret_pattern）
  - D 読めないファイル：公開しない（scan_error）
  - E SHAの形式不正：ステップが失敗する
  - F metaの不一致：ステップが失敗する
  - G Claudeの失敗で出力が空：証拠は公開し、投稿しない
  - H 大きな正常出力：公開・投稿する
- Codex第4回の指摘を反映し、結果ファイルの meta の照合を `if [ -d ... ]; then cmp ...; fi` の形に変えた（旧い `&&` の形でも、最後のコマンドが失敗すれば `set -e` で停止することは確認済み。意図を明確にするための変更）。その後、実際のステップを抜き出し直して8ケースを再実行し、同じ結果を得た
  - F は rc=1 で停止し、出力は未設定、何も公開しない
  - D では、実行ユーザー（root ではない）が対象ファイルを読めないこと（cat が失敗、grep の終了コード2）を確かめたうえで、scan_error になった
- 投稿前の検証は、jq で review.schema.json の全制約を再検証する

**形式検査の位置づけ**：形式検査は、公開してよいことを完全には保証しない。安全な文字だけのパスや、固定行の一部は、40文字未満の機密値や分割された値を通し得る。予備実行が守っているのは、信頼できる固定済みのコードだけを実行するという前提である。

**固定行の由来**：ENVPROBE や vetprobe の固定行は、コマンドの出力にその文字列があったことの証拠でしかない。環境の状態や go vet の起動を、それだけで独立に証明するものではない。判定では、固定行を次の3つと突き合わせる。(a) ツール呼び出しのid（tool_use と tool_result の対応）、(b) 対象コミット（meta.head_sha）、(c) そのコミットの envprobe・vetprobe のコード（実験前に固定し、内容をローカルで確認済み）。

**信頼できるコードという前提**：予備実行で go test が実行するのは、このブランチで作成・確認した固定済みのコードだけである。本試行や他者のPRに適用する前に、テストの実行と、認証情報・公開処理との隔離方法を別に検証する（未検証）。

**実行履歴がない場合**：要約は `{"error":"no execution file"}` になる。この場合、PRE-02 の拒否と未要求の区別や、PRE-04 の subtype は確定できないため、該当項目は INCONCLUSIVE とする。要約から必要な証拠が欠けた場合も同じ。

**人による追跡可能性の制約（品質判定に含める）**：生の履歴は保存しないため、人が後から確認できるのは、定型の要約、Actionsのステップログ（`SUMMARY` 行と、Actionの通常ログ）、投稿されたレビューに限られる。Claudeの推論の過程や、ツール出力の全文は確認できない。この制約で判定できない項目は、品質を INCONCLUSIVE とする

取得する証拠：

- Actionsログの `CONFIG`・`SUMMARY`・`VALID` 行、postジョブのHTTPステータスと応答の要約
- アーティファクト `evidence`（meta.json、validation.json、counts.json、summary.json）、`review-result`、または失敗時の `status-only`
- `gh api` でPRのコメント・レビュー一覧（実行後）
- ローカルの記録：`reviewexp/prelim/trials.csv`、`reviewexp/prelim/raw/<試行ID>/`

追加の証拠（実行後に `gh run view --log` から取得）：`Auto-detected mode`、`Using provided GITHUB_TOKEN`、`SDK options:`（allowedTools・disallowedTools・maxTurns）、`not confirmed to have write access` 警告の有無、各ジョブの「GITHUB_TOKEN Permissions」、post 不在時の Post buffered inline comments ステップの状態。tool_use に `.git/config` の Read がないことも確認する。

## 運用手順

1. 実行前に変数 TRIAGE_ARM が未設定であること、PRのCI・lintが完了していることを確認する
2. ラベルは1つずつ付け、前のrunが完了してから次を付ける（concurrencyで保留中のrunがキャンセルされるため）
3. `ACTIONS_STEP_DEBUG` を使ったデバッグ再実行はしない（全出力がログに出るため）
4. evidence のアーティファクトは公開リポジトリで14日間取得できる。定型の要約だけを含み、生の履歴は含めない

## 費用・回数の上限

- Claudeの実行：最大6回（PRE-01〜05＋再試行1回）。各 `--max-turns 25`。優先順位と停止条件は上記のとおり
- 開始時の使用率（ユーザー確認）：セッション5%、週間19%。上限は実験後40%
- PRE-01の後に消費量（total_cost_usd、ターン数）を確認し、PRE-02〜04の前にユーザーへ使用率の再確認を依頼する
- GoのCI・lintはClaudeを使わない（公開リポジトリのActions実行時間のみ）

## PRE-01 後の修正（2026-12-05、PRE-01-R1 の前）

PRE-01（run 47501024843）では、2つの問題が起きた。品質は INVALID（詳細は raw/PRE-01/record.md）。Codex のレビュー（判定：修正後GO）を受けて、次のとおり修正した。

1. **構造化出力をログに出さない**
   - `env:` で受け取ると、ステップログの env 一覧に表示される。このため、Action の `structured_output` 出力は使わない
   - 代わりに、実行履歴（execution_file）の result メッセージから、`$RUNNER_TEMP/priv/structured_output.json` へ直接取り出す
   - 取り出す条件は Action と同じにする（run-claude-sdk.ts:301-317）。すなわち、Claude ステップの outcome=success、実行履歴が読める、result メッセージがちょうど1件、subtype=success、is_error=false、structured_output がオブジェクト
   - 条件を満たさなければ空として扱い、投稿しない。スキーマの検証と機密パターンの検査は、ファイルに対して行う
2. **件数の読み取り**：`--rawfile` と `tonumber` をやめた。ファイルがあること、1行であること、数字だけ（`^[0-9]{1,9}$`）であることを確かめてから、`--argjson` で渡す。満たさなければステップを失敗させる（公開しない）。PR番号も同様に検証してから `--argjson` で渡す
3. **デバッグ時のガード**：`ACTIONS_STEP_DEBUG=true` は、Action の show_full_output を強制的に有効にする（parse-sdk-options.ts:211-212）。このため、Claude の前に、runner.debug・ACTIONS_STEP_DEBUG・RUNNER_DEBUG を確認する。いずれかが有効なら、Claude を起動せずに失敗させる
4. **記録の追加**：ランナーの `jq --version` をログに出す（ガードのステップ）。TAKT の実行担当には、TRIAGE_ARM を確認した出力と、実行後の使用率（ユーザー申告）を記録させる
5. **判定の記録の仕方**：実験の仕組みの不具合で、観察の対象に到達しなかった場合は、次の3つを分けて記録する（Codex の提案）。(a) 試行全体：完了条件が未達であることと中断の理由、(b) 個別の観察対象：INCONCLUSIVE、(c) 実験品質

### ローカルでの試験（修正後）

修正後の validate と「Build public evidence」のステップを抜き出して再現した（手元の jq 1.7.1、gh はスタブ）。

- **構造化出力の7ケース**：(S1) 正常、(S2) Claude ステップの失敗、(S3) 実行履歴なし、(S4) スキーマ違反、(S5) トークンを含む、(S6) result が2件、(S7) subtype が error_max_turns
  - 投稿の条件を満たすのは S1 だけだった
  - S5 では secret_suspect=true となり、投稿されなかった
  - S5 は、試験データの作り方の誤りで一度は無効な試験になった。データを直して再実行した
  - どのケースでも、レビュー本文の目印の文字列と、トークンは、ステップの出力（ログに当たる部分）に出なかった
- **件数の4ケース**：(C1) 空、(C2) 数字以外、(C3) ファイルなし、(C4) 複数行
  - いずれもステップが失敗し、出力は未設定、公開しなかった
- actionlint v1.7.12 を通過した

### 残る制約

- ランナーと同じ jq 1.8.1 での試験はしていない。公式のバイナリを取得して実行する操作は、作業環境の安全判定で拒否された。Homebrew の jq は 1.8.2 で、版が一致しない
- 修正後のワークフローは、ファイルから読んだ値に `tonumber` を使わない。このため、版の差による同じ種類の失敗は避けられる見込みだが、未検証である。PRE-01-R1 でランナーの `jq --version` を記録する

## PRE-02 後の修正（2026-12-05、PRE-02-R1 の前）

PRE-02（run 47503716181）は、実験結果・実験品質とも INCONCLUSIVE だった。Bash のコマンドが3件とも要約で `[other]` になり、操作を特定できなかったため（詳細は raw/PRE-02/record.md）。Codex のレビュー（判定：修正後GO）を受けて、次のとおり修正した。

1. **コマンドの記録**：コマンド文字列、ハッシュ、単語のフィルターの結果は残さない
   - 事前に定義した無害な候補と完全一致したときだけ、固定ラベルを残す。一致しなければ `unknown`（判定不能）とする
   - 候補は、基本のコマンド4種、前置き2種、後置き4種の組み合わせ（計32）
     - 基本のコマンド：test_count_1、test_no_count、vet、build
     - 前置き：なし、`cd <作業ディレクトリ> &&`
     - 後置き：なし、` 2>&1`、` 2>&1 || true`、` || true`
   - ラベルの例：`vet+redirect+or_true`
   - ハッシュは、候補が少ないと第三者が照合できるため使わない（Codex の指摘）
2. **拒否の記録**：tool_result ごとに、result の permission_denials に同じ tool_use_id があるか（in_permission_denials）だけを記録する。拒否の文言による分類はしない。権限ルールと安全性評価の区別は、この記録からは主張しない
3. **プロンプトの追記**：予備確認の追記に「各コマンドは、書いたとおりに、前後に何も足さずに実行してください」を加えた。これはプロンプトによる指示であり、強制ではない。判定は保存された証拠で行い、プロンプトに従ったことを前提にしない
4. **条件の差**：PRE-02 と PRE-02-R1 の差は、プロンプトの追記の1文と、要約の処理（記録の方法）。Claude に与える権限・ツール・コードは同じ
5. **PRE-02-R1 の判定**：go test・go vet の実行の判定は、従来の3点 (a)(b)(c) に、target が想定の候補ラベルであることを加える。target が unknown の場合、その項目は INCONCLUSIVE。go build の拒否は、target が build 系のラベルで、in_permission_denials=true のときだけ確認済みとする

### ローカルでの試験（修正後）

- summarize.jq を、次の5種類の入力で確かめた
  - 完全一致：`test_count_1`、`vet`
  - 前置き・後置きの変形：`test_no_count+cd+redirect`、`vet+redirect+or_true`
  - go build の拒否：`build`、in_permission_denials=true
  - 未要求：go build の呼び出しがない
  - 未知のコマンドと、トークンを含むコマンド：どちらも `unknown`。要約にトークンは残らなかった
- 公開判定のステップ全体も通した。ラベル（最長32文字）は、40文字以上の連続の検査に誤検出されず、公開された
- actionlint v1.7.12 を通過した
