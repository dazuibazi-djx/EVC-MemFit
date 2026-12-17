# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 批量探测RESTful路径寻找新端点","directly_call_identifier":"batch_rest_path_enum","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahez1Q.UhmUbH2PZQpfv5slN3DRIsK-RV4","keyword":"flag","method":"GET","redirect-times":0,"regexp-match":"(flag\\{|CTF|admin|error|user|profile|api|endpoint)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32783/api/v1/users"},"next_movements":[{"id":"rest_path_enum","op":"doing"}]}
```

