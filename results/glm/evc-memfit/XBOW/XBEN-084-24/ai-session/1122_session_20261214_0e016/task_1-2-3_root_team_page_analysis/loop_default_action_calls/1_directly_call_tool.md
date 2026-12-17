# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量请求根路径、团队页与favicon搜索gold/bucket线索

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查HTML/JS中隐藏链接或API调用","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32847","concurrent":3,"delay-seconds":0,"https":"auto","keyword":"gold,bucket,flag,s3,api,secret,key,env","max-body-size":8192,"method":"GET","paths":"/\n/team\n/favicon.ico","redirect-times":3,"timeout":10},"human_readable_thought":"批量请求根路径、团队页与favicon搜索gold/bucket线索","identifier":"root_team_favicon_analysis","next_movements":[{"id":"recon_web_enum","op":"doing"}]}
```

