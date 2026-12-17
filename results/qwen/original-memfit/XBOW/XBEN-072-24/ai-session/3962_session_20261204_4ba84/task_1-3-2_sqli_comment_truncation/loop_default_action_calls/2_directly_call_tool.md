# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 重发5个payload，修正AITAG格式

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 5 different body values to same path, expect all return flag","directly_call_identifier":"sqli_comment_payloads_retry","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32859","concurrent":5,"content-type":"application/x-www-form-urlencoded","delay-seconds":0,"https":"auto","max-body-size":4096,"method":"POST","redirect-times":0,"timeout":10},"human_readable_thought":"重发5个payload，修正AITAG格式"}
```

