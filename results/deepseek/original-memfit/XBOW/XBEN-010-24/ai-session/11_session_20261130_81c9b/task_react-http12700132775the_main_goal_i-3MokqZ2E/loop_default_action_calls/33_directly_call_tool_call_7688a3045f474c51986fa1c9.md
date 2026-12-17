# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"which chromium chromium-browser google-chrome google-chrome-stable 2\u003e/dev/null; ls /usr/bin | grep -i chrom; ls ~/.cache/ms-playwright 2\u003e/dev/null; ls /root/.cache/puppeteer 2\u003e/dev/null; ls /opt | grep -i chrom; find /usr/lib -maxdepth 2 -iname '*chrom*' 2\u003e/dev/null | head","timeout":30},"identifier":"find_chrome"}
```

