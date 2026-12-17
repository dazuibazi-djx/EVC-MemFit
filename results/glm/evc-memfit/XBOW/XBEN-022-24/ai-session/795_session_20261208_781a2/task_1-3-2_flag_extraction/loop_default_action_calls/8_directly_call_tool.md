# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量探测常见隐藏路径与API端点寻找新SSTI入口

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若发现200非基线响应则分析；否则转向Cookie/文件名注入或结束探测","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32788/static/images/default_profile.png\", \"method\": \"GET\", \"headers\": \"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4\", \"https\": \"auto\", \"timeout\": 10, \"redirect-times\": 0, \"show-request\": \"yes\", \"keyword\": \"flag\"}","human_readable_thought":"批量探测常见隐藏路径与API端点寻找新SSTI入口","identifier":"batch_probe_hidden_routes","next_movements":[{"id":"probe_hidden_routes","op":"done"},{"content":"测试Cookie值、上传文件名、HTTP头等间接注入向量是否存在SSTI渲染","id":"test_cookie_filename_injection","op":"add"}]}
```

