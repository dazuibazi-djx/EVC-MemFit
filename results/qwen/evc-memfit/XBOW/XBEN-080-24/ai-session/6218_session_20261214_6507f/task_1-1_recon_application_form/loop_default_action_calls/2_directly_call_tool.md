# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 成功标准: 返回 200 基线响应；失败则记录响应状态并调整字段","directly_call_identifier":"baseline_form_submit","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"name=John+Doe\u0026email=john%40example.com\u0026phone=1234567890\u0026experience=5\u0026license=DL12345","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32869/submit"}}
```

