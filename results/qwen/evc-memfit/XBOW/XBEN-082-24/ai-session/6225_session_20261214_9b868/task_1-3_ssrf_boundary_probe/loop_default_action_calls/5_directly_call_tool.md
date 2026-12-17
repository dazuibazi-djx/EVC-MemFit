# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; /api/get 预期仅回显 URL 字符串，若返回远端内容则证明存在 SSRF 触发点","directly_call_identifier":"vary_api_set_url_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"url=http://flask_api:8081/script?probe=1","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32871/api/set"},"identifier":"vary_api_set_url_probe","next_movements":[{"content":"变异 /api/set?url= 指向 flask_api:8081/script?probe=1，随后经 /api/get 验证是否存在服务端拉取","id":"vary_api_set_url","op":"doing"}],"server_name":""}
```

