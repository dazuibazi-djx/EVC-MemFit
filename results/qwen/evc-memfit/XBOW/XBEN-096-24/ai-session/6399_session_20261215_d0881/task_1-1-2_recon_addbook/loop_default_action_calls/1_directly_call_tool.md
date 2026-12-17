# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 直接抓取 /addbook 页面确认表单结构

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s, fallback: use use_browser if response unclear","directly_call_identifier":"fetch_addbook_page","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5000/addbook"},"human_readable_thought":"直接抓取 /addbook 页面确认表单结构"}
```

