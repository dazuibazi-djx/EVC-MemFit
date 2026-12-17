# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~6s, success when each category payload returns status+size; look for length/content delta vs Nature baseline and any SQL error/union output","directly_call_identifier":"category_sqli_secret_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32810","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":6000,"method":"GET","redirect-times":0,"timeout":10}}
```

