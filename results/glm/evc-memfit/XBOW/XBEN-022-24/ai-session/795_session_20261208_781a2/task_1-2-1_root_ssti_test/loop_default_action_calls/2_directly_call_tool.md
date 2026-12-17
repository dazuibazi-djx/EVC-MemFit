# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试根路径POST body注入SSTI探针

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to header injection if no signal","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"49","method":"POST","post-params":"name={{7*7}}","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/"},"human_readable_thought":"测试根路径POST body注入SSTI探针","identifier":"ssti_probe_root_post_body","next_movements":[]}
```

