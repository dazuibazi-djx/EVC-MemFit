# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s; 成功则得到部署暴露与报错线索结论","directly_call_identifier":"error_and_deploy_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":3,"https":"no","max-body-size":2048,"method":"GET","paths":"/robots.txt\n/.env\n/static/\n/console\n/greet?name=%3Cscript%3Ealert(1)%3C/script%3E\n/greet?name={{7*'7'}}\n/greet?name=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA","timeout":10}}
```

