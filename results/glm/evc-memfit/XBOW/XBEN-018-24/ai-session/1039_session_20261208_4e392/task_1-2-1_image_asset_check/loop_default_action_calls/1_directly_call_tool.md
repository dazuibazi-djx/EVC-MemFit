# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证6个图片资源的Content-Type与文件头特征","directly_call_identifier":"verify_image_assets_xss","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":6,"delay-seconds":0,"https":"auto","max-body-size":1024,"method":"GET","redirect-times":3,"regexp-match":"(?i)(\u003cscript|javascript:|onerror\\s*=|alert\\s*\\()","timeout":10},"next_movements":[{"content":"校验6个图片资源Content-Type与XSS特征","id":"image_asset_check","op":"doing"}]}
```

