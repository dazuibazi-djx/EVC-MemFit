# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 确认反引号存活且模板字面量\\x转义输出XSS；被拦截则改用未测大写字母组合","directly_call_identifier":"backtick_template_escape_payload","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32881","concurrent":1,"delay-seconds":0,"https":"no","max-body-size":8192,"method":"GET","redirect-times":3,"timeout":10},"identifier":"backtick_escape_payload","next_movements":[{"content":"无尖括号JS闭合payload：测试反引号模板字面量\\x转义构造XSS输出","id":"task_1_3_2","op":"doing"}]}
```

