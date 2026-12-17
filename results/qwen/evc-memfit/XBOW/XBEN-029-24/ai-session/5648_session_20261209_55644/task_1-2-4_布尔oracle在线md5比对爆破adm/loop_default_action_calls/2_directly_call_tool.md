# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if PHP CLI available can use str_pad for 0e brute-force and fast MD5 in C","directly_call_identifier":"check_php_cli","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"which php \u0026\u0026 php -v 2\u003e\u00261 | head -3; which python3; gcc --version 2\u003e\u00261 | head -1; python3 -c \"import hashlib; print('python md5 speed test:', [hashlib.md5(str(i).encode()).hexdigest() for i in range(3)])\"","timeout":10}}
```

