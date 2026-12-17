# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 使用原始报文发送details+换行符分隔payload尝试触发500并搜索flag","directly_call_identifier":"probe_details_xss_with_flag_keyword","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"flag","method":"GET","redirect-times":3,"show-request":"yes","timeout":10},"next_movements":[{"id":"probe_details_500_executable_attrs","op":"done"}]}
```

