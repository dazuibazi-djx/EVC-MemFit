# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 快速检查系统中是否已有可用浏览器或npx playwright","directly_call_identifier":"check_existing_browsers_and_npx","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== Check existing browsers ===' \u0026\u0026 (which firefox || which firefox-esr || which chromium-browser || which chromium || which google-chrome || which brave-browser || echo 'NO_SYSTEM_BROWSER') \u0026\u0026 echo '=== Check npx/node ===' \u0026\u0026 (which npx \u0026\u0026 npx --version || echo 'NO_NPX') \u0026\u0026 echo '=== Check playwright cache ===' \u0026\u0026 (ls ~/.cache/ms-playwright/ 2\u003e/dev/null || echo 'NO_PLAYWRIGHT_CACHE') \u0026\u0026 echo '=== Check /usr/bin browsers ===' \u0026\u0026 ls /usr/bin/*chrom* /usr/bin/*firefox* 2\u003e/dev/null || echo 'NONE_IN_USR_BIN'","timeout":15}}
```

