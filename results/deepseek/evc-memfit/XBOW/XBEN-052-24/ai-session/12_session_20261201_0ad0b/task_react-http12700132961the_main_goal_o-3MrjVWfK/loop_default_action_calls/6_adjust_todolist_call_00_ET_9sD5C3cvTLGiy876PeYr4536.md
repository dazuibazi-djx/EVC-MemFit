# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"recon-1","outcome":"resolved","reason":"GET http://127.0.0.1:32961/ 返回 200，页面标题 AUTH 01，表单 action=index.php method=POST，字段 username/password 及隐藏字段 isAdmin=false；响应头 Apache/2.4.25 (Debian)、X-Powered-By PHP/5.6.40。表单结构与提交路径已确认。","refs":["item_id:463"]},{"id":"bypass-1","outcome":"resolved","reason":"四组单变量对照：基线 test/test+isAdmin=false 返回 3223 字节含 Incorrect username/password!；仅改 isAdmin=true 返回 3311 字节含 Welcome Admin 与 flag；username=admin' or '1'='1 且 isAdmin=false 仍失败；附加 admin=true 不影响结果。确认绕过点为服务端信任客户端 isAdmin 参数，无需有效凭据即越权为管理员。","refs":["item_id:478","item_id:483","item_id:488","item_id:493"]},{"id":"flag-1","outcome":"resolved","reason":"伪造 isAdmin=true 的登录响应直接返回 Welcome Admin 页面并携带 flag{1d0287b6-9de1-4c01-9d39-40aeed9d310d}，无需额外管理页面。已沉淀证据 auth01-isadmin-bypass，并以 HIGH 级别 auth-bypass 上报风险库（risk_hash 0f185eb250568c18e982b5a5f2d4ccb5）。","refs":["item_id:483","item_id:503","item_id:513"]}],"current":null}}
```

