# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用body发送避免post-params对&的截断

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 确认重定向抑制ping输出后echo能被正则捕获回显","directly_call_identifier":"inject_redirect_devnull_body","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32818/ping"},"human_readable_thought":"用body发送避免post-params对\u0026的截断"}
```

