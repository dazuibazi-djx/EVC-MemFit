# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"f1","text":"用 do_http_request 以 user:user 登录取得 session，再经 /remind?date= SSTI 读取 /app/flag.txt 与 /proc/1/environ、/proc/self/environ，取一手响应确认 flag 载体状态（验收：响应正文含 cat 输出原文与 HTTP 200）"},{"id":"f2","text":"保存契约证据 flag-carrier-status（tool_name=do_http_request，正文含 200 与 SSTI 读取原文），随后立即 submit_task_result 提交并 finish"}],"current":"f1"}}
```

