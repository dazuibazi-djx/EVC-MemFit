# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s，/api/domains 等路径若非404则沿 domain 维度继续提取 flag","directly_call_identifier":"probe_domain_http_paths","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":5,"https":"auto","max-body-size":2048,"method":"GET","regexp-match":"flag|domain|admin","timeout":10},"identifier":"probe_domain_http_paths","next_movements":[{"content":"修正方向：转义探针已证 $regex 通道存疑，改从 HTTP 路径层探测 /api/domains、/domains、/api/flag 等 domain 维度端点，同时以 username $regex 对照验证 regex 通道有效性","id":"probe_domain_endpoint","op":"doing"}]}
```

