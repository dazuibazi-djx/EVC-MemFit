# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~45s, 使用Python3 selenium+firefox headless拦截alert弹窗并提取flag","directly_call_identifier":"python3_selenium_firefox_xss_flag","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":60},"next_movements":[{"id":"node_xss_flag_extract","op":"done"},{"content":"使用Python3 selenium+firefox headless加载XSS payload URL，通过webdriver捕获alert弹窗内容或DOM中的flag字符串","id":"python3_selenium_firefox_flag","op":"add"}]}
```

