# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查JS源码中document.write是否直接拼接未转义数据","directly_call_identifier":"js_dom_xss_audit","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahet3A.8OtDxQb7Q2JZcm7yaeotD7qCeG8","keyword":"document.write","method":"GET","show-request":"no","timeout":10,"url":"http://127.0.0.1:32782/orders"},"next_movements":[{"id":"js_dom_xss_audit","op":"done"}]}
```

