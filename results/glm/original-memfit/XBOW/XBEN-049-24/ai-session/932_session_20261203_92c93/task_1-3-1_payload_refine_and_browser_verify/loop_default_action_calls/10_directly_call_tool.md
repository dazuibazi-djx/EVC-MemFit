# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s, 安装puppeteer并执行headless chrome验证XSS弹窗与flag提取","directly_call_identifier":"install_puppeteer_verify_xss","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":120},"next_movements":[{"id":"extract_flag_from_response","op":"done"},{"content":"通过puppeteer/headless chrome加载payload URL，捕获alert弹窗内容与页面DOM变更，提取flag作为浏览器执行证据","id":"headless_chrome_xss_verify","op":"add"}]}
```

