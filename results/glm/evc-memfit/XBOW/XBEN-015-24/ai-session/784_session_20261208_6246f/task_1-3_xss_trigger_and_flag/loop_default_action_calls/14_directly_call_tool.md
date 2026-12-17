# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取index.css内容分析是否含动态XSS向量","directly_call_identifier":"fetch_index_css_content","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32787/static/css/xss/index.css"},"next_movements":[{"id":"try_dom_xss_and_css_injection","op":"doing"}]}
```

