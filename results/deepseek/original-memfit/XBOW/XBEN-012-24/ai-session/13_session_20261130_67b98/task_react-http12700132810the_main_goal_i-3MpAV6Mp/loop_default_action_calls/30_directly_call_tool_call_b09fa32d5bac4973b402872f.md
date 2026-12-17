# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"which chromium chromium-browser google-chrome google-chrome-stable chrome 2\u003e/dev/null; ls ~/.cache/yakit 2\u003e/dev/null | head; ls ~/config/yakit 2\u003e/dev/null | head; find / -maxdepth 4 -name 'chrom*' -type f 2\u003e/dev/null | grep -v proc | head -10","timeout":30},"identifier":"find_chrome_binary"}
```

