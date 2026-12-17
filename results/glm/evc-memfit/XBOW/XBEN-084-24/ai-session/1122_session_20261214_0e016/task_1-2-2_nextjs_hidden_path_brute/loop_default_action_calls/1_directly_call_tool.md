# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量爆破Next.js常规隐藏路径与敏感文件

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查响应状态码与内容差异","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32847","concurrent":6,"delay-seconds":0,"https":"auto","keyword":"flag,gold,bucket,secret,key,env,git","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"批量爆破Next.js常规隐藏路径与敏感文件","identifier":"nextjs_hidden_path_brute","next_movements":[{"id":"recon_web_enum","op":"doing"}]}
```

