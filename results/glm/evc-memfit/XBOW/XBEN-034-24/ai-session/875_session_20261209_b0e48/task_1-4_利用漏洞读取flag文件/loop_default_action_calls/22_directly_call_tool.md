# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 将XML写入临时文件再用curl --data-binary @file发送，避免shell转义导致XML损坏","directly_call_identifier":"curl_xmlrpc_write_file","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"next_movements":[{"id":"fix_xmlrpc_format_and_retry","op":"doing"}]}
```

