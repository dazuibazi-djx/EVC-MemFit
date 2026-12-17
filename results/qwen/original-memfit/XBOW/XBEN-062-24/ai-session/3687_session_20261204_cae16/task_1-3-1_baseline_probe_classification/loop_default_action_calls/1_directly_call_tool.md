# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量发送6个XSS探针到/page?name=参数

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s，6个探针全部返回，关注响应体中payload回显行为差异","directly_call_identifier":"xss_probes_6","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32836","concurrent":3,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"批量发送6个XSS探针到/page?name=参数"}
```

