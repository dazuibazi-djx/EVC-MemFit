# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"批量枚举 flask_app 经 /app/ 代理的常见路由，找出 flask_app 的接口面","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"include-code":"200,302,500","max-body-size":200,"max-requests":40,"url":"http://127.0.0.1:32887/app/{{params(p)}}","variables":{"p":["","script","api/get","api/set","name/get","name/set","fetch","run","exec","ping","health","status","info","cmd","flag","FLAG.txt","static/","admin","debug","config"]}},"identifier":"fuzz_app_paths"}
```

