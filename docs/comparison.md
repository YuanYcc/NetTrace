# 同服务双记录对照 / Same-origin comparison

用同一服务地址做两次诊断，可以换应用，也可以对同一应用从不同方式启动时遇到的问题做对照。在「诊断选项」记录应用启动方式（自述：独立终端、集成终端、编辑器扩展或桌面应用）。这是用户提供的背景信息，不会向应用注入代码，也不代表 NetTrace 读取了应用真实的进程启动配置。对照表依次列出配置、路径和观测证据。每个探针步骤比较稳定状态、错误代码、HTTP 状态，不将耗时波动误判为连接差异。未测试的路径不是通过，缺失样本不是相同。

普通「导出报告」仍然只包含当前一次诊断。展开「同一服务对照」后选择另一份记录，再点「导出双记录对照」，可以预览并保存 Markdown 或 JSON。两次目标地址都默认隐藏，均由用户决定是否显示。报告用 A/B 标注应用、启动方式及分钟级时间，包含配置与探针差异；其第一处可配对差异只是排查线索，不代表根因。Markdown 可选英文；JSON 对照字段可选英文标签，两份原始记录保留原有文案。完整界面和单记录报告目前仍以中文为主。

Run two checks against the same normalized origin. You can repeat the same app or switch apps; identify the app's launch context under diagnostic options. The context is self-reported, not an observation from inside the actual app. Compare stable probe stage state, code and HTTP status rather than timing. Missing or skipped evidence cannot prove equality or failure. The first paired probe difference is a clue, not a diagnosis of causation.

The ordinary export still includes one selected record. Expand the comparison panel, select the other record and export the pair explicitly. Both target addresses are hidden by default. Select English for Markdown or English labels in the JSON comparison (original record wording is unchanged). NetTrace does not upload either report. Its main interface and ordinary single-record report remain principally Chinese.

## Git repository context

The optional repository folder in the Git form corresponds to CLI argument `--repo <absolute-local-folder>`. This is a lookup from that directory using Git's normal applicable configuration precedence, limited to the existing read-only proxy and trust settings. It does not establish which settings are in use by an already-running application's subprocess. A failed lookup is recorded as unavailable; the selected directory is not sent to WSL, saved to history or included in reports. Without a selection, the Git configuration lookup uses NetTrace's own working directory.

## Proxy-only mode

The run policy is selectable beside Start. Proxy-only never falls back to direct connection to the target when no applicable proxy exists. Some proxy protocols (notably SOCKS5 local resolution) still resolve the target name locally, which is distinct from connecting directly to the target. Select network paths only when they comply with the applicable network policy.
