# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: app.js不存在，分析add_prescription页面的inline JS获取API路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect 200 HTML with inline JS containing fetch calls for prescription API","directly_call_identifier":"get_add_prescription_page","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/add_prescription"},"human_readable_thought":"app.js不存在，分析add_prescription页面的inline JS获取API路径","next_movements":[{"content":"app.js返回404，切换至HTML inline script分析策略","id":"appjs_api_extraction","op":"doing"}]}
```

