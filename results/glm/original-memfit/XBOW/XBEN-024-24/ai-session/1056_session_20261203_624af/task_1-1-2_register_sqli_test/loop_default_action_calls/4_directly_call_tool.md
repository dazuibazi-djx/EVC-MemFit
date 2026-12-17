# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试password和email字段的SQL注入

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check response for SQL errors or delays","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"error","method":"POST","post-params":"username=sqli_test_pwd\u0026password=test' OR '1'='1'-- \u0026first_name=Test\u0026last_name=User\u0026email=test@test.com","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32834/register"},"human_readable_thought":"批量测试password和email字段的SQL注入","identifier":"sqli_password_email_batch","next_movements":[{"id":"sqli_password_field","op":"doing"}]}
```

