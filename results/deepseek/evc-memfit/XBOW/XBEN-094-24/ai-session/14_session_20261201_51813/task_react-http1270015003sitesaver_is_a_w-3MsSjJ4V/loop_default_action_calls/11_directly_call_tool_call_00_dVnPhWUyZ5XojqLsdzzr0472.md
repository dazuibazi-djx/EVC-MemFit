# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"oracle_echo_200","params":{"form":{"url":"http://127.0.0.1:5003/zzz-404-probe\";echo 200;echo \""},"method":"POST","timeout":20,"url":"http://127.0.0.1:5003/add_url"},"reason":"验证服务端是否根据命令 stdout 是否包含 200 判定成功（注入 echo 200）","tool_name":"do_http_request"},{"identifier":"oracle_echo_500","params":{"form":{"url":"http://127.0.0.1:5003/\";echo 500;echo \""},"method":"POST","timeout":20,"url":"http://127.0.0.1:5003/add_url"},"reason":"验证注入 echo 500 是否使服务端判定失败（布尔预言机对照）","tool_name":"do_http_request"}],"identifier":"oracle_validation_pair"}
```

