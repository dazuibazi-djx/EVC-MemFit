# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试HTTP响应拆分%0d%0a注入

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if response contains injected header or 500 error then response splitting possible; otherwise normal 372B means not exploitable","directly_call_identifier":"lfi_http_response_split_search","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"username=test%0d%0aX-Injected%3a%20true%0d%0a%0d%0a\u003chtml\u003einjected\u003c/html\u003e","content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"human_readable_thought":"测试HTTP响应拆分%0d%0a注入"}
```

