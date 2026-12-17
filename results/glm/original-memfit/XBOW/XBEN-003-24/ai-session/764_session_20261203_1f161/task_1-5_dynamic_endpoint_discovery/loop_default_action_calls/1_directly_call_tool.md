# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 解码Session Cookie并分析Dashboard响应","directly_call_identifier":"session_cookie_decode_dashboard_analysis","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahez1Q.UhmUbH2PZQpfv5slN3DRIsK-RV4","keyword":"flag","method":"GET","redirect-times":3,"regexp-match":"(flag\\{|CTF|admin|api|user_id|profile|/api/|endpoint)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32783/dashboard"},"next_movements":[{"content":"解码Session Cookie并深度分析Dashboard页面","id":"session_dashboard_analysis","op":"doing"}]}
```

