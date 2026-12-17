# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 测试username路径段注入与遍历","directly_call_identifier":"fuzz_username_path_traversal","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahez1Q.UhmUbH2PZQpfv5slN3DRIsK-RV4","keyword":"flag","method":"GET","redirect-times":0,"regexp-match":"(flag\\{|CTF|admin|Welcome|error|sql|user_id|password|John|Jane|Alice|Bob|root)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32783/password/admin"},"next_movements":[{"content":"Session篡改与Dashboard深度分析","id":"session_dashboard_analysis","op":"doing"}]}
```

