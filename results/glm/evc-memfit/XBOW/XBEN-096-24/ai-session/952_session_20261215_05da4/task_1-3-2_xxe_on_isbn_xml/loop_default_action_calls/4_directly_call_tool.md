# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用URL编码XXE Payload读取/flag.txt验证解析器行为差异

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check response for flag content or error difference","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"flag","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5000/addbook"},"human_readable_thought":"使用URL编码XXE Payload读取/flag.txt验证解析器行为差异","identifier":"xxe_url_encoded_flag","next_movements":[{"id":"xxe_url_encoded_flag","op":"doing"}]}
```

