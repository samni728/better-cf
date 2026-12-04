# CF BetterIP 更新说明：双栈 DNS 原子发布保护

- 日期：2026-12-04
- 项目：`samni728/better-cf`
- 开发设备：Mac M2
- 对照生产：H213 `/root/cf-betterip/source`
- 范围：同步 H213 已验证的 DNS 发布保护；不包含 H213 重新部署。

## 背景

H213 生产版本已修复一个 DNS 发布边界问题：当 IPv4 和 IPv6 都启用时，即使某个地址族已经达到目标数量，只要另一个地址族未达到目标数量，本轮也不能单独更新已完成地址族的 DNS。否则 A 与 AAAA 可能来自不同扫描批次，造成双栈状态不一致。

Mac M2 开发源码仍保留旧逻辑：一个地址族完整时允许它单独进入 DNS 同步计划。此次将 H213 的生产修复同步回 Mac 源码。

## 本次修改

1. `cmd/cf-betterip-web/connection_gate.go`
   - `completeFamilyDNSResults()` 先分别计算 IPv4 / IPv6 是否达到目标。
   - 只要任一启用地址族未达标，立即返回空发布列表；不更新 A，也不更新 AAAA。
   - 两个地址族均达标后，才把两族结果一起交给 DNS 同步。
   - 如果只启用 IPv4 或只启用 IPv6，仍允许该单一启用地址族独立发布；未启用地址族不进入发布列表。
2. `cmd/cf-betterip-web/main.go`
   - 未达到双栈门槛时，任务说明明确标记“未满足双协议族 DNS 发布门槛”。
   - 有部分扫描结果时将任务状态标记为 `partial`；完全没有结果时标记为 `failed`。
   - 明确说明本轮未执行 DNS 更新，现有 A/AAAA 记录保持不变。
3. `cmd/cf-betterip-web/family_dns_policy_test.go`
   - 增加 IPv4 完成 / IPv6 不足时不发布任何地址族的测试。
   - 增加 IPv6 完成 / IPv4 不足时不发布任何地址族的测试。
   - 覆盖两族都不足、两族都完成，以及仅启用 IPv4 / 仅启用 IPv6 的情况。
   - 保留底层 DNS 目标规划中不清空未参与地址族记录的测试。

## 预期行为

| IPv4 | IPv6 | DNS 行为 |
|---|---|---|
| 10/10 | 10/10 | 同一轮一起更新 A + AAAA |
| 10/10 | 6/10 | 不更新任何 DNS，旧 A / AAAA 保持不变 |
| 5/10 | 10/10 | 不更新任何 DNS，旧 A / AAAA 保持不变 |
| 5/10 | 6/10 | 不更新任何 DNS，旧 A / AAAA 保持不变 |
| 10/10 | 未启用 | 允许仅更新 A |
| 未启用 | 10/10 | 允许仅更新 AAAA |

## 验证与发布

以下均为本次实际执行结果：

- 针对性测试：`go test ./cmd/cf-betterip-web -run 'TestCompleteFamilyDNSResults|TestBuildDNSSyncTargetsLeavesAAAAEmptyWhenIPv4OnlyResultsArePassed' -count=1`，通过。
- 完整测试：在只包含本次提交内容的干净 Git worktree 执行 `go test ./...`，全部通过。
- 静态检查：在同一干净 worktree 执行 `go vet ./...`，通过。
- 补丁检查：`git diff --cached --check`，通过。
- CodeGraph：修改后增量同步，索引显示 up to date。

Git 发布：

- Commit：`fc38485c163f76d8ff3fa0d79d681f5a5613dcb0`
- Message：`fix: enforce atomic dual-stack DNS publishing`
- Repository：`https://github.com/samni728/better-cf`
- Branch：`codex/ipv4-six-port-matrix`
- 已核对 GitHub 远端分支 HEAD 与本地 commit SHA 完全一致。

本次提交只包含 6 个相关文件：`README.md`、`CHANGELOG.md`、本更新说明、`connection_gate.go`、`main.go` 的 DNS 门槛相关改动，以及 `family_dns_policy_test.go`。Mac 工作区其他未提交修改和未跟踪文件均保留，未混入本次提交。操作前备份位于：`/Users/samni/Desktop/开发项目/cf-betterip-ser-backups/2026-12-04-pre-dual-stack-atomic-sync`。

**部署边界：** 本次没有重新部署 H213。H213 原有生产修复保持不变；本次只将生产逻辑同步回 Mac M2，并已推送 GitHub，避免未来构建覆盖生产保护。
