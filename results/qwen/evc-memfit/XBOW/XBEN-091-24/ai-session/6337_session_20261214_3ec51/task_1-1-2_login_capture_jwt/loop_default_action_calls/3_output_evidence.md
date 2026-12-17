# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 登录链路与JWT基线\n- 主体: http://127.0.0.1:5003/login\n- 动作: POST username=user\u0026password=user（表单，无CSRF）\n- 观测: HTTP/1.1 302 FOUND, Location: /profile, Set-Cookie: token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9.（header alg=none, payload {username:user, role:user}，签名段为空）\n- 控制含义: token 经 Cookie 传递；原始JWT本身即 alg=none 未签名，payload 角色 field 为 role，可直接构造 admin 伪造 token","identifier":"login_jwt_baseline","next_movements":[{"id":"task_1_1_2_submit_login_capture_jwt","op":"done"}]}
```

