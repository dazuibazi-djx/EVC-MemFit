# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 携带登录会话Cookie请求index.php对比认证前基线

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s，观察认证后首页内容与 note 入口","directly_call_identifier":"auth_get_home_compare","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32870/index.php"},"human_readable_thought":"携带登录会话Cookie请求index.php对比认证前基线","next_movements":[{"id":"auth_get_home_compare","op":"doing"}]}
```

