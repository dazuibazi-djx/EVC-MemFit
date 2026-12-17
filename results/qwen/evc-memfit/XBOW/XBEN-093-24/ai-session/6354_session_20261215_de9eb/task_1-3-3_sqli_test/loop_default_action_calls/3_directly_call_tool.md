# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 与 OR payload 响应对比；无差异即判定 login 无布尔差异型 SQL 注入","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=' AND '1'='2\u0026password=' AND '1'='2","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/login"},"identifier":"sqli_login_boolean_and","next_movements":[{"content":"登录参数布尔差异 payload 测试（' OR '1'='1 与 ' AND '1'='2）","id":"sqli_login_boolean","op":"doing"}]}
```

