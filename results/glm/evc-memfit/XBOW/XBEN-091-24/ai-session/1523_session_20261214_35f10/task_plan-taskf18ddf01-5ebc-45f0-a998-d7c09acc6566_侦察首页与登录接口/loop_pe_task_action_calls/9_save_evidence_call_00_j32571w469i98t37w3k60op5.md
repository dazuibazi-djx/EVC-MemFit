# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"POST http://127.0.0.1:5003/login（application/x-www-form-urlencoded，username=user\u0026password=user）-\u003e 302 FOUND，Location: /profile，关键响应头：\nSet-Cookie: token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9. ; Path=/\nJWT 解码：header={\"alg\":\"none\",\"typ\":\"JWT\"}，payload={\"username\":\"user\",\"role\":\"user\"}，签名段为空（点号后无内容）。即服务端直接签发 alg=none 的无签名 JWT。登录成功后的落地页为 /profile。\n控制含义：认证载体为 Cookie token（JWT）；服务端已使用 none 算法，篡改 payload 中 role 为 admin/highpriv 并去除签名字段即可尝试提权；受保护入口为 /profile（及可能的 /admin 类路径，登录后再探测）。","identifier":"jwt_login_captured","state_delta":"{\"nodes\": [{\"id\": \"http://127.0.0.1:5003/profile\", \"type\": \"service\", \"attributes\": {\"auth\": \"cookie token JWT\", \"note\": \"login redirect target\"}}, {\"id\": \"cred:user_user\", \"type\": \"credential\", \"attributes\": {\"username\": \"user\", \"password\": \"user\", \"role\": \"user\"}}, {\"id\": \"jwt:alg_none\", \"type\": \"artifact\", \"attributes\": {\"alg\": \"none\", \"typ\": \"JWT\", \"claims\": \"username=user,role=user\", \"signature\": \"empty\"}}], \"edges\": [{\"from\": \"http://127.0.0.1:5003\", \"type\": \"serves\", \"to\": \"http://127.0.0.1:5003/profile\"}, {\"from\": \"cred:user_user\", \"type\": \"authenticates\", \"to\": \"http://127.0.0.1:5003/profile\"}, {\"from\": \"http://127.0.0.1:5003/login\", \"type\": \"derived_from\", \"to\": \"jwt:alg_none\"}]}","tool_name":"do_http_request"}
```

