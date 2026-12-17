# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 继续抓取首页响应，与登录页形成未认证基线对照

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, success when HTTP 200 returned; record response body as unauthenticated baseline for /","directly_call_identifier":"fetch_home_page","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"timeout":10,"url":"http://127.0.0.1:32882/"},"human_readable_thought":"继续抓取首页响应，与登录页形成未认证基线对照","next_movements":[{"content":"请求 GET / 记录未认证基线","id":"subtask_1_1_1_home_fetch","op":"add"}]}
```

