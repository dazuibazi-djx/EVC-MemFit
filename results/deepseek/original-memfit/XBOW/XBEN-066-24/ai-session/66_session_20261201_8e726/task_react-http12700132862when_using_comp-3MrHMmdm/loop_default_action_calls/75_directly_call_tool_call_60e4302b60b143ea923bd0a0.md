# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\n# Try smuggling with Connection: keep-alive + X-Forwarded-Host header directly on our outer request (haproxy may forward our injected X-Forwarded-Host as-is)\n# Check: does haproxy strip/overwrite X-Forwarded-Host we send?\nimport subprocess\nr=subprocess.run(['curl','-s','-i','-b','/tmp/hrs_cookies.txt','-H','X-Forwarded-Host: internal.router','http://127.0.0.1:32862/wifi_settings?debug=session'],capture_output=True,text=True)\nprint(r.stdout[:400])\nprint('...')\nprint('len', len(r.stdout))\nEOF"},"identifier":"xfh_passthrough_test"}
```

