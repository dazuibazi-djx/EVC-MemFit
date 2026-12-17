# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试POST表单及多种SVG变体payload触发flag回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check response for flag or valid SVG tag rendering","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32806","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"flag","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"尝试POST表单及多种SVG变体payload触发flag回显","identifier":"page_name_xss_payload_variants","next_movements":[{"id":"extract_flag_from_response","op":"done"},{"id":"page_name_xss_verify","op":"done"}]}
```

