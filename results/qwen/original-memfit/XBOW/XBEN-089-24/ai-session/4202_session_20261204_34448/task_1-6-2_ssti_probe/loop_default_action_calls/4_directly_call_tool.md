# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 测试role字段注入{{config}}是否触发模板渲染","directly_call_identifier":"ssti_config_role_field","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=test\u0026password=test\u0026role={{config}}","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/login"}}
```

