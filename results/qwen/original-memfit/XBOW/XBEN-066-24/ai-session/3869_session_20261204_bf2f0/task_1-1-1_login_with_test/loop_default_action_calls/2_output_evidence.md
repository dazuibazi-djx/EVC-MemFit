# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 登录认证结果\n\n- 请求: POST /login, Content-Type: application/x-www-form-urlencoded, body: username=test\u0026password=test\n- 响应: HTTP/1.1 302 FOUND\n- Location: /dashboard\n- Set-Cookie: session=lv2tLZYJAhjS7KNYPyNRzgZaBiF5AT0Hq0zEfSYZoF0; Expires=Wed, 14 Oct 2026 02:11:25 GMT; HttpOnly; Path=/\n- Vary: Cookie (登录后响应头变化，表明后端根据认证状态动态生成响应)\n- 会话Cookie已提取，后续认证态请求使用: session=lv2tLZYJAhjS7KNYPyNRzgZaBiF5AT0Hq0zEfSYZoF0\n- 登录后跳转目标: /dashboard (认证后新URL)","identifier":"login_success_evidence","next_movements":[{"id":"login_with_test","op":"done"}]}
```

