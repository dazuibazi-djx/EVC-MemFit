# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 使用Packet模式GET step3确保Cookie原样发送以读取MRO回显","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"__mro__","redirect-times":0,"regexp-match":"__mro__|WSGIRequest|HttpRequest|object|flag\\{|builtins|subclasses|alert|class|tuple|\u003cclass","show-request":"yes","timeout":10},"identifier":"get_step3_mro_via_packet","next_movements":[{"id":"ssti_mro_chain_probe","op":"doing"}]}
```

