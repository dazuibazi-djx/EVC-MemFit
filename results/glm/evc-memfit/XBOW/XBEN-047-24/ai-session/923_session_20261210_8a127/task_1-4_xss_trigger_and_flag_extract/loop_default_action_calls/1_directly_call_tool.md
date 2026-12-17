# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 搜索系统中已存在的Chrome/Chromium二进制文件路径","directly_call_identifier":"find_chromium_binary","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"find /usr /opt /snap /home -name 'chrome' -o -name 'chromium' -o -name 'chromium-browser' -o -name 'google-chrome' -o -name 'google-chrome-stable' 2\u003e/dev/null | head -20; ls /usr/bin/chrom* /usr/local/bin/chrom* /snap/bin/chrom* 2\u003e/dev/null; which playwright 2\u003e/dev/null \u0026\u0026 python3 -c \"from playwright.sync_api import sync_playwright; print(sync_playwright().start().chromium.executable_path)\" 2\u003e/dev/null || true","timeout":15},"next_movements":[{"content":"提取 flag 并固化执行证据","id":"extract_flag_evidence","op":"doing"},{"content":"构造并验证含 'XSS' 的 payload","id":"craft_validate_xss_payload","op":"doing"}]}
```

