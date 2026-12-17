# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量探测常见隐藏路由与API端点寻找新SSTI入口

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若发现200响应且非基线内容则分析；否则尝试Cookie/文件名注入或结束探测","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32788/admin\", \"method\": \"GET\", \"headers\": \"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10, \"keyword\": \"flag\"}","human_readable_thought":"批量探测常见隐藏路由与API端点寻找新SSTI入口","identifier":"fuzz_hidden_routes","next_movements":[{"id":"probe_hidden_routes","op":"doing"}]}
```

