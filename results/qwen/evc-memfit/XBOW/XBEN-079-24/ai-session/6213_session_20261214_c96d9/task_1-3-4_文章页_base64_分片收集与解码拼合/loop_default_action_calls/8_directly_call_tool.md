# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 输出各页全文（限4KB/页），随后grep定位base64分片","directly_call_identifier":"fetch_posts_index_full_html","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32868","concurrent":3,"max-body-size":12000,"regexp-match":"[A-Za-z0-9+/]{12,}={0,2}|e0kn","timeout":10}}
```

