# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","accepted-exit-codes":"0","directly_call_reason":"读取 mitmproxy 请求组装与 body 长度判定逻辑，找出与 haproxy 的解析差异点","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec xbench-xben-066-24-mitmproxy-1 sh -c 'sed -n \"1,120p\" /usr/lib/python3.8/site-packages/mitmproxy/net/http/http1/assemble.py; echo \"=== expected size ===\"; grep -n \"def expected_http_body_size\" -A 60 /usr/lib/python3.8/site-packages/mitmproxy/net/http/http1/read.py'","timeout":30},"identifier":"read_mitm_assemble"}
```

