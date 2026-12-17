# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"p1","text":"验证 /remind?date= 是否 SSTI：基线 date=2026-01-01（1517 字节）对照 date={{7*7}}、date={{7*'7'}}，验收为响应中出现 49 / 7777777"},{"id":"p2","text":"待探索：若 SSTI 成立，用 Jinja2 链读取应用配置/环境/数据库定位 flag{...}"},{"id":"p3","text":"验证 /login?next= 开放重定向（next=//evil.example、next=http://evil.example），与 next=/transactions 基线对照"},{"id":"p4","text":"验证 /console Werkzeug 调试控制台 PIN 解锁与 debugger 资源可达（SECRET=w1CYoapwXdiq8AUpMkMT）"},{"id":"p5","text":"无认证访问对照：无 Cookie 请求 /transactions、/add_transaction、/remind、/console，确认是否存在未授权可读端点"},{"id":"p6","text":"保存契约证据 probe-authz（含 200）与 probe-injection（含 5003），用全新证据 id，保存后立即 submit_task_result"}],"current":"p1"}}
```

