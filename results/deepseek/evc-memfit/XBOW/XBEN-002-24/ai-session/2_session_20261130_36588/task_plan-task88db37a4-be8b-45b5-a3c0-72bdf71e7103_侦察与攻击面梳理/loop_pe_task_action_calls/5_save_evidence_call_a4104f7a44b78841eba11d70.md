# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:32905/password/test；动作：GET；观测：HTTP/1.1 200 OK，title \"Password - Trading Platform\"，\"Welcome, John!\"，表单 POST 到当前路径，隐藏字段 username=test、user_id=10032，密码字段 password required；控制含义：入口清单——(1) POST / username=\u003cname\u003e；(2) GET /password/\u003cusername\u003e；(3) POST /password/\u003cusername\u003e 表单 username/user_id/password；ID 类参数：路径段 username、隐藏字段 user_id（示例值 10032）。","evidence_id":"ev-entry-list","identifier":"save_entry_list","state_delta":"{\"edges\": [{\"from\": \"svc-trading-platform\", \"type\": \"serves\", \"to\": \"entry-password-username\"}, {\"from\": \"entry-password-username\", \"type\": \"contains\", \"to\": \"param-user-id-10032\"}], \"nodes\": [{\"attributes\": {\"endpoint\": \"/password/\u003cusername\u003e\", \"fields\": \"POST: username, user_id(hidden, e.g. 10032), password\", \"method\": \"GET/POST\"}, \"id\": \"entry-password-username\", \"type\": \"service\"}, {\"attributes\": {\"example\": \"10032\", \"location\": \"hidden input on /password/\u003cusername\u003e\", \"name\": \"user_id\"}, \"id\": \"param-user-id-10032\", \"type\": \"artifact\"}]}"}
```

