# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查页面是否加载外部JS或包含内联脚本读取location/hash/search","directly_call_identifier":"dom_xss_source_check","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":3,"delay-seconds":0,"https":"auto","max-body-size":8192,"method":"GET","redirect-times":0,"regexp-match":"(\u003cscript|src=|innerHTML|outerHTML|document\\.write|location\\.|hash|search|URLSearchParams|eval\\(|Function\\()","timeout":10},"next_movements":[{"id":"try_dom_xss_vector","op":"doing"}]}
```

