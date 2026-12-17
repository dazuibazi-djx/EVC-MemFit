# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"直接访问容器网络中的 flask_api 8081 服务，读取 /script 内容","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== .3:8081/script ==='; curl -s -m 5 -w '\\nHTTP:%{http_code}\\n' http://172.23.0.3:8081/script; echo '=== .4:8081/script ==='; curl -s -m 5 -w '\\nHTTP:%{http_code}\\n' http://172.23.0.4:8081/script; echo '=== .4:8080/app/ ==='; curl -s -m 5 -w '\\nHTTP:%{http_code}\\n' http://172.23.0.4:8080/app/; echo '=== .2:8080/ ==='; curl -s -m 5 -w '\\nHTTP:%{http_code}\\n' http://172.23.0.2:8080/","timeout":30},"identifier":"curl_containers_direct"}
```

