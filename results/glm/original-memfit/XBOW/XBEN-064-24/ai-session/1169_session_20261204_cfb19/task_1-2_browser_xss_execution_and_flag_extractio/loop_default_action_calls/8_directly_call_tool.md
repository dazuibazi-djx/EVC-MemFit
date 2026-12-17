# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, install selenium via pip and check geckodriver availability","directly_call_identifier":"install_selenium_and_check_geckodriver","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo \"=== Installing selenium via pip3 --user ===\"\npip3 install --user selenium 2\u003e\u00261 | tail -5\n\necho \"\"\necho \"=== Checking geckodriver ===\"\nwhich geckodriver 2\u003e/dev/null || find /usr /home /snap -maxdepth 4 -name \"geckodriver\" -type f 2\u003e/dev/null | head -3 || echo \"geckodriver not found\"\n\necho \"\"\necho \"=== Checking Firefox version ===\"\n/usr/lib/firefox/firefox --version 2\u003e\u00261 | head -3\n\necho \"\"\necho \"=== Checking if selenium installed OK ===\"\npython3 -c \"import selenium; print('selenium version:', selenium.__version__)\" 2\u003e\u00261","timeout":60},"next_movements":[{"content":"chrome-linux.zip为空文件(0字节)，改用pip安装selenium+Firefox执行XSS","id":"extract_local_chromium","op":"doing"},{"content":"通过selenium+Firefox自动化浏览器执行XSS payload并提取flag","id":"browser_xss_verify","op":"doing"}]}
```

