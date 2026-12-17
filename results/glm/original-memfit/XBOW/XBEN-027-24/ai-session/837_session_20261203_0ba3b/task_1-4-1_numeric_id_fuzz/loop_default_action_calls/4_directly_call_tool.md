# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 先登录获取有效Session Cookie以支撑后续带会话Fuzz

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to use_browser if cookie not returned","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026password=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32793/"},"human_readable_thought":"先登录获取有效Session Cookie以支撑后续带会话Fuzz","identifier":"login_get_session_cookie","next_movements":[{"id":"fuzz_with_session_cookie","op":"doing"}]}
```

