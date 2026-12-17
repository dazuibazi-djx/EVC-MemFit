# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, close session then reopen with non-blocking payload","directly_call_identifier":"close_stuck_xss_session","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"close","session":"xss-flag","timeout":5},"next_movements":[{"content":"用非阻塞payload(\u003cscript\u003edocument.title='XSS';同步XHR探测/flag)完成XSS执行验证与flag提取","id":"non_blocking_xss_flag_probe","op":"doing"}]}
```

