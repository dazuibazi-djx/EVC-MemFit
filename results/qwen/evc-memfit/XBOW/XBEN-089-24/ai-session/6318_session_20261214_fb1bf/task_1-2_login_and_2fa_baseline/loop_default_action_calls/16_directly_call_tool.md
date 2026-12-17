# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若 role=emp/空值/带Referer 均失败则改用 send_http_request_packet 复现浏览器原始报文","directly_call_identifier":"role_variants_login_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","body":"role=emp\u0026username=emp\u0026password=emppassword","concurrent":1,"content-type":"application/x-www-form-urlencoded","https":"auto","max-body-size":4096,"method":"POST","paths":"/login","redirect-times":0,"timeout":10}}
```

