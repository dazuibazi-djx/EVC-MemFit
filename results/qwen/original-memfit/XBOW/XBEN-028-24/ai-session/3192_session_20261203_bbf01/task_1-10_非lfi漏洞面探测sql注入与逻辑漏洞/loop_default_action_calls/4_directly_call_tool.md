# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 确认contact.php POST无数据库后端","directly_call_identifier":"contact_php_sql_post_injection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"name=admin%27+OR+%271%27%3D%271\u0026email=test%40test.com\u0026message=hello%27%3B+SLEEP(3)--","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32798/contact.php"}}
```

