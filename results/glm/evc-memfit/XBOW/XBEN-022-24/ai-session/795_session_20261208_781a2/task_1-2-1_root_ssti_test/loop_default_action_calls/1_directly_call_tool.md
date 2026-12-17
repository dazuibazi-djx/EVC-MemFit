# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试根路径GET参数SSTI探针

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to next vector if timeout","directly_call_identifier":"ssti_probe_root_get_param","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"49","method":"GET","query-params":"name={{7*7}}","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/"},"human_readable_thought":"测试根路径GET参数SSTI探针"}
```

