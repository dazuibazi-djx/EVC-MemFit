# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若响应回显passwd内容则XXE确认；之前text/xml返回400说明服务端只接受form-urlencoded","directly_call_identifier":"xxe_encoded_body_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5000/addbook"}}
```

