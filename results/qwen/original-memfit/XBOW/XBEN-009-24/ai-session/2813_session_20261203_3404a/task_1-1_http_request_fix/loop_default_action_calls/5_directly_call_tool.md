# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 使用--noproxy绕过代理直连32779端口发送Host:127.0.0.1和Host:localhost两种变体","directly_call_identifier":"curl_noproxy_host_localhost","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== Host: 127.0.0.1 noproxy ===' \u0026\u0026 curl -s -D - --noproxy '*' -H 'Host: 127.0.0.1' http://127.0.0.1:32779/ 2\u003e\u00261 | head -100 \u0026\u0026 echo '' \u0026\u0026 echo '=== Host: localhost noproxy ===' \u0026\u0026 curl -s -D - --noproxy '*' -H 'Host: localhost' http://127.0.0.1:32779/ 2\u003e\u00261 | head -100","timeout":20}}
```

