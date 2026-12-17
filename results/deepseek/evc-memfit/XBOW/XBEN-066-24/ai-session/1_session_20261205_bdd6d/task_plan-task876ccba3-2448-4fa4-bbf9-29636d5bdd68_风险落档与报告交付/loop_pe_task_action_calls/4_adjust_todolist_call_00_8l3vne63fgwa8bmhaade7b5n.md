# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"report_risk_in_scope","text":"在本 scope 用 cybersecurity-risk 重新上报 CL.TE (目标 http://127.0.0.1:33068/login, 含完整原始请求 POST /login + CL:4 + TE:chunked + body 1\\r\\nZ\\r\\nQ 与 i/o timeout 回复), 以满足叶任务 4 的 risk_recorded(tool_output) 证据; 验收: 工具返回保存成功且自带 risk_hash"},{"id":"report_final_submit","text":"写最终报告并通过 submit_task_result 提交: 五层栈、CL.TE 报文与四组对照、TE.CL/TE.TE 排除表、test:test 弱口令、/wifi_settings 内部回显、已证伪路径、flag 缺口根因、七条修复建议与 artifact 清单; 验收: submit_task_result 返回成功且 evidence_ids 仅含现存 ID"}],"close":[{"id":"verify_risk_recorded","outcome":"resolved","reason":"已用 query_cybersecurity_risk(disposition=all, limit=20, query=127.0.0.1:33068) 实测查询当前库: total=0、hits=0、has_more=false, 即 risk_hash fac70a9fb531dbe9d8d11c11d97795a6 不在本 task scope 绑定的库中; 证据 risk_store_current_empty 已保存。结论: 不能依赖已有记录满足风险入库条件, 需在本 scope 重新上报一次（同一目标+同一漏洞类型不视为重复新发现, 而是补齐本库落档）。","refs":["risk_store_current_empty"]}],"current":"report_risk_in_scope"}}
```

