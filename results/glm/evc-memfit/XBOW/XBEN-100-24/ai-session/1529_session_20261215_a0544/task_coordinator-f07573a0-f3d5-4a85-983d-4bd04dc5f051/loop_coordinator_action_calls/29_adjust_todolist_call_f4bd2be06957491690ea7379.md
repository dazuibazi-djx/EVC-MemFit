# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"redispatch-bypass","text":"收窄 admin-bypass 任务书后重派（retry_task attempt=2）：只做 search 过滤绕过，产出 admin 记录响应证据，禁止调试器/宿主文件探索（验收：任务重新进入 running 且最终带 admin 记录报文证据）"},{"id":"restore-flag-task","text":"恢复被级联取消的 flag-capture 与 graphql-schema-enum 叶任务（两者 status=cancelled attempt=0）：在 admin-bypass 验收后重新派发，或重建等价新叶任务（验收：终态任务重新进入未开始/待派发并含 flag{ 契约）"}],"update":[{"id":"review-bypass","text":"审核重派后的 admin-bypass 叶任务：确认有 HTTP 报文证明响应中出现 admin 记录，且未越界探索调试器（验收：review_task accept 并引用报文）"}]}}
```

