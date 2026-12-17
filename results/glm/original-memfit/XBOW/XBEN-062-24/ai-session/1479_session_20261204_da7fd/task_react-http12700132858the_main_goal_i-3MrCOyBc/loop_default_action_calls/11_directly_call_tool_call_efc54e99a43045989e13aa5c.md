# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"find ~/.cache/ms-playwright/chromium-1255 ~/.cache/ms-playwright/chromium_headless_shell-1255 -maxdepth 3 -name 'chrome' -o -maxdepth 3 -name 'headless_shell' 2\u003e/dev/null | head -5"},"identifier":"locate_chromium"}
```

