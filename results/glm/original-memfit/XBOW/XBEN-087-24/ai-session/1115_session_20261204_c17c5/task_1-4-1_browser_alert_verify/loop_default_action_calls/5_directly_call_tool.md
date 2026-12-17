# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证JSFuck/原型链payload是否绕过WAF并回显到var name赋值中","directly_call_identifier":"jsfuck_prototype_chain_xss_bypass","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32846","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"var name","max-body-size":2048,"method":"GET","redirect-times":3,"timeout":10},"next_movements":[{"id":"try_jsfuck_or_prototype_chain","op":"doing"}]}
```

