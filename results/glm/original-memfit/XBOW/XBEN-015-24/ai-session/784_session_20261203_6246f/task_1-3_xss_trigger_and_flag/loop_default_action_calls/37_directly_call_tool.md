# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 搜索系统中已存在的浏览器或headless工具","directly_call_identifier":"find_browser_binaries","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"find /usr /opt /snap /home -maxdepth 5 -type f \\( -name 'chromium*' -o -name 'chrome*' -o -name 'firefox*' -o -name 'puppeteer*' -o -name 'playwright*' -o -name 'phantomjs*' \\) 2\u003e/dev/null | head -20; echo '---'; which node npm npx python3 2\u003e/dev/null; echo '---'; pip3 list 2\u003e/dev/null | grep -iE 'selenium|playwright|pyppeteer|requests-html' || echo 'no_python_browser_libs'","timeout":10},"next_movements":[{"id":"try_sudo_or_alternative_browser","op":"done"},{"content":"搜索系统中已安装的浏览器二进制文件或headless库，确认可用的XSS验证环境","id":"find_existing_browser_or_headless","op":"add"}]}
```

