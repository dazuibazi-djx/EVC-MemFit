# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送测试凭据登录请求以捕获 API 响应结构与认证契约

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect JSON or redirect response","directly_call_identifier":"login_post_with_test_credentials","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026password=test","url":"http://127.0.0.1:32786/"},"human_readable_thought":"发送测试凭据登录请求以捕获 API 响应结构与认证契约","identifier":"verify_auth_endpoint_contracts","next_movements":[{"content":"利用测试凭据 test:test 发起登录 POST 请求以捕获 API 会话令牌和返回结构","id":"subtask_1_1_3","op":"doing"},{"content":"基于有效凭证探测需鉴权的 API 接口","id":"extract_authed_api_paths","op":"add"}],"server_name":""}
```

