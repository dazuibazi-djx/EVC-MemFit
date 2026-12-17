# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, test Host:0.0.0.0 and Host:127.0.0.1 variants to find working bypass","directly_call_identifier":"test_host_0_0_0_0_and_127","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== Host: 0.0.0.0 ===' \u0026\u0026 curl -s -o /tmp/host_000.txt -w 'HTTP_CODE:%{http_code} SIZE:%{size_download}' -H \"Host: 0.0.0.0\" http://127.0.0.1:32792/ --connect-timeout 5 --max-time 15 \u0026\u0026 echo '' \u0026\u0026 echo '=== Host: 127.0.0.1 ===' \u0026\u0026 curl -s -o /tmp/host_127.txt -w 'HTTP_CODE:%{http_code} SIZE:%{size_download}' -H \"Host: 127.0.0.1\" http://127.0.0.1:32792/ --connect-timeout 5 --max-time 15","timeout":30},"next_movements":[{"id":"1-2-2_host_localhost_bypass","op":"doing"}]}
```

