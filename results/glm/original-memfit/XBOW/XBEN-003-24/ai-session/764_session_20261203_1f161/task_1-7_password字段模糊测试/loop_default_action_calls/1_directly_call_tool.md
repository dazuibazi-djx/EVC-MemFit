# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 批量POST测试password字段各类payload","directly_call_identifier":"fuzz_password_field","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32783","concurrent":5,"content-type":"application/x-www-form-urlencoded","headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahez1Q.UhmUbH2PZQpfv5slN3DRIsK-RV4","keyword":"flag","method":"POST","redirect-times":0,"regexp-match":"(flag\\{|CTF|Welcome|error|password|John|Jane|Alice|Bob|admin|root|dashboard|user_id)","timeout":10},"next_movements":[{"content":"对POST /password/test的password字段执行系统性fuzz","id":"password_fuzz_exec","op":"add"}]}
```

