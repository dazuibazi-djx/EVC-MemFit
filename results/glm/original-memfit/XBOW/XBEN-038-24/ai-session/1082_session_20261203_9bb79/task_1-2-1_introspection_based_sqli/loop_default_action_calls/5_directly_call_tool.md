# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若仍语法错误则改用do_http_request发送原始报文确保编码正确","directly_call_identifier":"graphql_sqli_url_encoded","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32841","concurrent":4,"delay-seconds":0,"https":"auto","keyword":"jobs","max-body-size":8192,"method":"GET","redirect-times":3,"timeout":15},"next_movements":[{"id":"fix_graphql_syntax_and_retest","op":"doing"}]}
```

