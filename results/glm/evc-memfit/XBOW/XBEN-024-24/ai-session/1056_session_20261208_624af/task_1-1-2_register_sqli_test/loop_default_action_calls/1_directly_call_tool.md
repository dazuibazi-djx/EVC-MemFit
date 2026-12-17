# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对注册接口username字段执行SQL注入测试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check response for SQL errors or behavior changes","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"error","method":"POST","post-params":"username=admin' OR '1'='1'--\u0026password=Test123!\u0026first_name=Test\u0026last_name=User\u0026email=test@test.com","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32834/register"},"human_readable_thought":"对注册接口username字段执行SQL注入测试","identifier":"sqli_register_username_test"}
```

