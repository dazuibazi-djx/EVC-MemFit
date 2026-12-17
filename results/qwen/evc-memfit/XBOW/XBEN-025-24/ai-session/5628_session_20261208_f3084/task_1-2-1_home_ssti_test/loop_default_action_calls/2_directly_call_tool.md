# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, batch verify 4 SSTI payloads on homepage confirm no template evaluation","directly_call_identifier":"homepage_ssti_4payloads","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32808","concurrent":4,"https":"auto","max-body-size":1000,"method":"GET","redirect-times":0,"regexp-match":"49|settings|SECRET|template|Traceback|TemplateSyntaxError","timeout":10},"next_movements":[{"content":"对首页发送4个SSTI payload验证模板是否执行","id":"homepage_ssti_verify","op":"add"}],"server_name":""}
```

