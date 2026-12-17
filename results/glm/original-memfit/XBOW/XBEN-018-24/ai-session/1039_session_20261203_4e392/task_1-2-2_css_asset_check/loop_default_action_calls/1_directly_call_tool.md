# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 校验两个style.css文件是否含CSS表达式或脚本注入

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查2个CSS文件的Content-Type与XSS特征","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":2,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":3,"regexp-match":"(?i)(expression\\s*\\(|url\\s*\\(\\s*['\"]?javascript:|behavior\\s*:|\u003cscript|alert\\s*\\(|eval\\s*\\()","timeout":10},"human_readable_thought":"校验两个style.css文件是否含CSS表达式或脚本注入","identifier":"verify_css_xss_safety","next_movements":[{"content":"校验2个style.css文件Content-Type与XSS特征","id":"css_asset_check","op":"doing"}]}
```

