# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s；若 /name/ 返回 flask_api 响应或错误差异则 name 被用作主机名，构成 SSRF/信任调用链","directly_call_identifier":"name_as_hostname_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=flask_api:8081/script","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32871/name/set"},"next_movements":[{"id":"ssti_probe_name","op":"done"},{"content":"name 渲染为原文非 SSTI；改为验证 name 是否被用作主机名触发服务端请求","id":"verify_exploit","op":"doing"}],"server_name":""}
```

