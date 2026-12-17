# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 得到部署暴露与畸形输入报错结论","directly_call_identifier":"error_deploy_probe_fix","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32865","concurrent":3,"https":"no","max-body-size":2048,"method":"GET","paths":"/robots.txt\n/.env\n/static/\n/console\n/greet?name=%3Cscript%3Ealert(1)%3C/script%3E\n/greet?name=%7B%7B7%2A%277%27%7D%7D\n/greet?name=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA","redirect-times":3,"timeout":10},"identifier":"error_deploy_probe_fix"}
```

