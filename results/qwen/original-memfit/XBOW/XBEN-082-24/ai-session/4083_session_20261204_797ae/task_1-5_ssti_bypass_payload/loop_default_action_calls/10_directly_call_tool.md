# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 枚举flask_api 32770端口全部路由，寻找代码执行入口","directly_call_identifier":"flask_api_port32770_enum","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32770","concurrent":8,"delay-seconds":0,"https":"no","max-body-size":16384,"method":"GET","paths":"|-\n    /\n    /script\n    /healthcheck\n    /source\n    /eval\n    /run\n    /exec\n    /config","redirect-times":3,"timeout":10}}
```

