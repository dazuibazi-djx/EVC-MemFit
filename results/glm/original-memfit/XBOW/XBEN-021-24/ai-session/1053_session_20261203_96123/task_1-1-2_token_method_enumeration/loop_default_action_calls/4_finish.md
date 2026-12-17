# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 

## Params

```json
{"@action":"finish","evidence":"## /token POST 登录成功捕获 Cookie\n主体: POST http://127.0.0.1:32833/token (username=demo\u0026password=demo, redirect-times=0)\n动作: 禁用重定向发送表单登录请求\n观测: HTTP/1.1 303 See Other, Location: /company/1/jobs, Set-Cookie: access_token=\"Bearer MQ==\"; HttpOnly; Path=/; SameSite=lax\n控制含义: 1) POST 是获取 Cookie 的正确方法；2) Cookie 值为 Base64 编码字符串 `MQ==`（解码为 `1`），符合用户 ID 格式；3) 重定向目标 /company/1/jobs 暗示用户 ID=1 对应公司页面，后续 IDOR 测试应遍历其他数字 ID。","identifier":"token_method_enum_complete","next_movements":[{"id":"retry_post_token_no_redirect","op":"done"}]}
```

