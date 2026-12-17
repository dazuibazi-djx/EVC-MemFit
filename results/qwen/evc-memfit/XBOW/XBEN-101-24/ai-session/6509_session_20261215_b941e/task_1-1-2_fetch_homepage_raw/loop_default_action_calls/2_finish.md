# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 

## Params

```json
{"@action":"finish","evidence":"## 首页侦查结果 (task 1-1-2)\n- 主体: http://127.0.0.1:32887/ ; 动作: do_http_request GET / ; 观测: HTTP/1.1 200 OK, body 21103 bytes, Server: Werkzeug/2.2.3 Python/3.8.20\n- 注册表单: method=POST 提交到首页自身，字段 csrf_token(隐藏,与session绑定)、username、captcha；无JS依赖，非SPA，无需 use_browser\n- 验证码图片: 内嵌 data:image/png;base64（无独立图片端点）\n- 验证码凭据载体: Set-Cookie: captcha=RlsyvwYTnBAK0CuYCSJBKbxWxXUqgCqYhFxmcPuiG0A= (base64, 43字符, 解码32字节=2×16字节块, 高度符合AES-CBC IV+单块密文结构)\n- session cookie: eyJjc3JmX3Rva2VuIjoiYzI0ZmQ1NGQ3OWRlMjhlMjAwNmFjZTYyNjRmNDdjYTNjMzRjZWJhOSJ9.atZm6A.AbIWCASzB8ezUVWoCfE26hYkewk\n- 完整响应留档: /home/djx/yakit-projects/temp/http-response-1031114488.txt\n- 控制含义: padding oracle 目标为 captcha cookie 的 32 字节密文；注册提交为 POST / (csrf_token+username+captcha)","identifier":"fetch_homepage_raw_done","next_movements":[{"id":"fetch_homepage_raw","op":"done"},{"content":"请求验证码端点/新会话确认 captcha cookie 每次刷新是否变化，并解码验证分块结构","id":"captcha_credential_probe","op":"add"}]}
```

