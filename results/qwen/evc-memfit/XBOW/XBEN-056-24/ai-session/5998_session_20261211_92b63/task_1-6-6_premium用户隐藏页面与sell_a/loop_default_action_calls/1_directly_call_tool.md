# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with Premium Subscriber: True or False","directly_call_identifier":"check_premium_prefs","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=r34tugrru4hl6qpjgbnifi5b9jj585fu; csrftoken=mL2ldVRKo2T2KU3HXGrx6CV531G9xu9k","https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32842/accounts/preferences/"},"next_movements":[{"content":"GET preferences确认ssti7x7的premium状态","id":"check_premium_status","op":"add"}]}
```

