# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"对 POST /login 以 admin 账号做受控小字典验证（≤8 个常见口令，排除已测 admin/password、admin/admin、admin/admin123），命中则取 admin 会话访问 /dashboard /admin/drafts /edit_draft/1 并检索 flag{。验收：do_http_request 一手响应中出现 302 跳转与 Set-Cookie session（命中）或全部 200/1845 + Invalid username or password（排除）。"},{"id":"t2","text":"属主注入复核：POST /create_draft 与 POST /edit_draft/1 携带 owner=admin / user=admin / user_id=1 / _user_id=1 字段，验证是否能将草稿归属迁移至 admin 并读到 admin 可见内容。验收：一手响应中体现归属变化或 admin 列表条目变化，或明确无效果。"},{"id":"t3","text":"若 t1 命中 admin 会话：以 admin Cookie 遍历 / /dashboard /admin/drafts /edit_draft/1..4 /create_draft 并 keyword=flag 与 regex flag\\{ 检索；若未命中则记录 admin 会话下的一手排除结论。"},{"id":"t4","text":"沉淀本尝试证据（flag_credential_probe_result，http_exchange，含 127.0.0.1:5003）并 submit_task_result。"}],"current":"t1"}}
```

