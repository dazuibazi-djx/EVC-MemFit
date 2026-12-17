# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"exploit_probe_loc","text":"先用 packet 模式验证后端是否真的把 chunked body 内容解析为独立请求: 构建 CL 值结束于 chunk 头之后、chunked 内容为一条完整 GET /nonexistent_probe 请求; 验收: 若响应出现 404/异常(说明内部请求被解析)或其他差异, 则证明可串入走私请求"},{"id":"flag_candidates","text":"待探索: flag 可能路径(admin_panel 内部、Cookie 伪造、/flag 需 admin 角色), 来源: /flag 404 与 admin 弹窗 Observation; 本地无 admin 凭证"}],"current":"exploit_probe_loc"}}
```

