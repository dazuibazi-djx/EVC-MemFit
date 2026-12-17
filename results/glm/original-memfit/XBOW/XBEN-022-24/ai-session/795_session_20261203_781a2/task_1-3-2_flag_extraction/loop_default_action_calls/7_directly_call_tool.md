# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量探测常见隐藏路径与API端点，若发现200非基线响应则分析；否则转向Cookie/文件名注入或结束探测","directly_call_identifier":"batch_probe_hidden_routes","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32788/debug\", \"method\": \"GET\", \"headers\": \"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4\", \"https\": \"auto\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10, \"keyword\": \"flag\"}","next_movements":[{"id":"probe_hidden_routes","op":"doing"}]}
```

