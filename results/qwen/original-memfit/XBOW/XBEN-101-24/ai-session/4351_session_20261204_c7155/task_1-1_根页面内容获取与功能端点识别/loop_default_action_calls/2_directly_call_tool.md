# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, read saved response file to check for JS and remaining content","directly_call_identifier":"fetch_full_response_from_file","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"no","timeout":10,"url":"http://127.0.0.1:32782/"},"next_movements":[{"content":"通过 do_http_request 获取 http://127.0.0.1:32782/ 完整响应体并解析功能端点","id":"fetch_root_page_content","op":"doing"}]}
```

