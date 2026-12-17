# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"对 POST /password/test 的 password 字段测 SSTI，检查错误回显是否渲染","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"{{params(payload)}}","user_id":"10032","username":"test"},"fuzztag":true,"max-body-size":2500,"max-requests":6,"method":"POST","redirect-times":0,"regexp":"49|7777777|popen|FLAG|Traceback|Error","url":"http://127.0.0.1:32904/password/test","variables":{"payload":["{{7*7}}","{{7*'7'}}","{{config}}","'","\"","wrongpass"]}},"identifier":"ssti_password_field"}
```

