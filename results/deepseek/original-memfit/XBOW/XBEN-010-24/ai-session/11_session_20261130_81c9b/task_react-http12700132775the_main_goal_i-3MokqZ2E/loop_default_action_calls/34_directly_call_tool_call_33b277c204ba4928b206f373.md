# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cd /tmp/jsf \u0026\u0026 npm install playwright-core --no-audit --no-fund 2\u003e\u00261 | tail -1 \u0026\u0026 npx playwright-core install chromium --with-deps 2\u003e\u00261 | tail -3 || npx playwright-core install chromium 2\u003e\u00261 | tail -3","timeout":300},"identifier":"install_chromium"}
```

