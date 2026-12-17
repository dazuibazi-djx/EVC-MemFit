# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 响应与无参基线一致即LFI否定; fallback do_http_request","directly_call_identifier":"lfi_traversal_four_pages","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32884","concurrent":3,"delay-seconds":0,"https":"auto","max-body-size":2048,"method":"GET","query-params":"file=../../../../etc/passwd","redirect-times":3,"timeout":10},"identifier":"lfi_traversal_four_pages"}
```

