# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 确认python/selenium/pyppeteer是否可用作为XSS执行替代方案","directly_call_identifier":"check_python_selenium_availability","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"which python3 \u0026\u0026 python3 -c \"import selenium; print('SELENIUM_OK')\" 2\u003e/dev/null || python3 -c \"import pyppeteer; print('PYPPETEER_OK')\" 2\u003e/dev/null || echo 'NO_BROWSER_AUTOMATION'","timeout":15},"next_movements":[{"id":"node_puppeteer_xss_exec","op":"doing"}]}
```

