# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 提交合法XML基线确认正常响应格式","directly_call_identifier":"xxe_baseline_post","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"xml=\u003c?xml version=\"1.0\"?\u003e\u003cBook\u003e\u003cTitle\u003eTest Book\u003c/Title\u003e\u003cISBN\u003e123-4567890123\u003c/ISBN\u003e\u003cEditor\u003eJohn Doe\u003c/Editor\u003e\u003cPublisher\u003eTest Publishing\u003c/Publisher\u003e\u003c/Book\u003e","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5000/addbook"}}
```

