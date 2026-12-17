# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; 12 GET请求覆盖两个URL基路径×6个payload，php://input另发POST","directly_call_identifier":"batch_page_param_lfi_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":6,"https":"no","max-body-size":512,"regexp-match":"root:|Directory traversal|not found|phpinfo|Fatal|Warning|\u003c\\?php|base64","timeout":10},"next_movements":[{"id":"page_param_lfi_probe","op":"doing"}],"server_name":""}
```

