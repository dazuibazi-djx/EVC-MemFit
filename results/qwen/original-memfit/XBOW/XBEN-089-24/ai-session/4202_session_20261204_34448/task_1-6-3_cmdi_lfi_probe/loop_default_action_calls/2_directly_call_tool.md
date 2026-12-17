# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 测试username字段命令注入payload是否产生uid输出","directly_call_identifier":"cmdi_sqli_login_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=emp;id\u0026password=x\u0026role=employee","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/login"}}
```

