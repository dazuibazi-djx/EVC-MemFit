# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check available headless browsers and JS runtimes for XSS execution","directly_call_identifier":"check_headless_browser_env","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== Checking Headless Browser Availability ==='; which google-chrome chromium chromium-browser firefox 2\u003e/dev/null; echo '---'; which node python3 2\u003e/dev/null; echo '---'; npm list -g puppeteer playwright 2\u003e/dev/null | head -5; pip3 list 2\u003e/dev/null | grep -iE 'selenium|playwright|pyppeteer' || echo 'No Python browser libs found'","timeout":10},"next_movements":[{"content":"使用可用的headless浏览器或JS引擎访问XSS payload URL并提取flag","id":"headless_xss_flag_extract","op":"add"}]}
```

